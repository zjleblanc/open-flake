package controller

import (
	"context"
	"errors"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/discovery"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

const (
	pgClaimName = "data-of-postgres-0"
	tlsName     = "tls"
	sharedClaim = "shared"
)

func withIngress(o *v1alpha1.OpenFlake) {
	o.Spec.Ingress = &v1alpha1.IngressSpec{Host: testHost}
}

func notFound(t *testing.T, c client.Client, obj client.Object, name string) {
	t.Helper()
	err := c.Get(context.Background(), types.NamespacedName{Name: name, Namespace: "ns"}, obj)
	if !apierrors.IsNotFound(err) {
		t.Errorf("%T %s: want NotFound, got %v", obj, name, err)
	}
}

func condition(t *testing.T, c client.Client, typ string) *metav1.Condition {
	t.Helper()
	return meta.FindStatusCondition(get(t, c, &v1alpha1.OpenFlake{}, "of").Status.Conditions, typ)
}

func TestBackendStrategyFollowsAttachmentsAccessMode(t *testing.T) {
	cases := map[string]struct {
		mut  func(*v1alpha1.OpenFlake)
		want appsv1.DeploymentStrategyType
	}{
		"default RWO":    {nil, appsv1.RecreateDeploymentStrategyType},
		"RWX":            {func(o *v1alpha1.OpenFlake) { o.Spec.Attachments.AccessMode = corev1.ReadWriteMany }, appsv1.RollingUpdateDeploymentStrategyType},
		"existing claim": {func(o *v1alpha1.OpenFlake) { o.Spec.Attachments.ExistingClaim = sharedClaim }, appsv1.RollingUpdateDeploymentStrategyType},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r, c := newReconciler(t, false, newOF(tc.mut))
			reconcileOnce(t, r)
			got := get(t, c, &appsv1.Deployment{}, "of-backend").Spec.Strategy.Type
			// The fake client applies no defaults, so an unset type is RollingUpdate.
			if got == "" {
				got = appsv1.RollingUpdateDeploymentStrategyType
			}
			if got != tc.want {
				t.Errorf("strategy = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestCredentialsSecretIsRetained(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	if sec := get(t, c, &corev1.Secret{}, "of-credentials"); len(sec.OwnerReferences) != 0 {
		t.Errorf("credentials must outlive the OpenFlake, got owners %v", sec.OwnerReferences)
	}
}

func TestMissingCredentialsStopWhenDatabaseVolumeExists(t *testing.T) {
	pvc := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: pgClaimName, Namespace: "ns"}}
	r, c := newReconciler(t, false, newOF(nil), pvc)
	res, err := r.Reconcile(context.Background(),
		ctrlRequest())
	if err != nil {
		t.Fatal(err)
	}
	if res.RequeueAfter <= 0 {
		t.Error("expected a requeue: a PVC delete is not watched")
	}
	notFound(t, c, &corev1.Secret{}, "of-credentials")
	notFound(t, c, &appsv1.StatefulSet{}, "of-postgres")
	cond := condition(t, c, CondReconciled)
	if cond == nil || cond.Status != metav1.ConditionFalse || cond.Reason != "CredentialsMissing" {
		t.Errorf("unexpected condition: %+v", cond)
	}
	if a := condition(t, c, CondAvailable); a == nil || a.Status != metav1.ConditionFalse {
		t.Errorf("Available must be False: %+v", a)
	}
}

func TestExistingCredentialsAreAdoptedOverExistingVolume(t *testing.T) {
	pvc := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: pgClaimName, Namespace: "ns"}}
	sec := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "of-credentials", Namespace: "ns"},
		Data: map[string][]byte{
			keyPostgresPassword: []byte("pg"), keySecretKey: []byte("sk"), keyAdminPassword: []byte("ad"),
		},
	}
	r, c := newReconciler(t, false, newOF(nil), pvc, sec)
	reconcileOnce(t, r)
	if got := get(t, c, &corev1.Secret{}, "of-credentials"); string(got.Data[keyPostgresPassword]) != "pg" {
		t.Error("existing password was replaced")
	}
	get(t, c, &appsv1.StatefulSet{}, "of-postgres")
}

func TestRecreatedSecretIsRegeneratedOnlyWithoutVolume(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	if err := c.Delete(context.Background(), get(t, c, &corev1.Secret{}, "of-credentials")); err != nil {
		t.Fatal(err)
	}
	// The StatefulSet controller would have created the PVC by now.
	if err := c.Create(context.Background(),
		&corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: pgClaimName, Namespace: "ns"}}); err != nil {
		t.Fatal(err)
	}
	reconcileOnce(t, r)
	notFound(t, c, &corev1.Secret{}, "of-credentials")
}

func TestClearingIngressDeletesIngressAndURL(t *testing.T) {
	r, c := newReconciler(t, false, newOF(withIngress))
	reconcileOnce(t, r)
	get(t, c, &networkingv1.Ingress{}, "of")
	if get(t, c, &v1alpha1.OpenFlake{}, "of").Status.URL == "" {
		t.Fatal("status.url not published")
	}

	of := get(t, c, &v1alpha1.OpenFlake{}, "of")
	of.Spec.Ingress = nil
	if err := c.Update(context.Background(), of); err != nil {
		t.Fatal(err)
	}
	reconcileOnce(t, r)
	notFound(t, c, &networkingv1.Ingress{}, "of")
	if u := get(t, c, &v1alpha1.OpenFlake{}, "of").Status.URL; u != "" {
		t.Errorf("status.url = %q, want cleared", u)
	}
}

func TestClearingIngressDeletesRoute(t *testing.T) {
	r, c := newReconciler(t, true, newOF(withIngress))
	reconcileOnce(t, r)
	route := &unstructured.Unstructured{}
	route.SetGroupVersionKind(routeGVK)
	get(t, c, route, "of")

	of := get(t, c, &v1alpha1.OpenFlake{}, "of")
	of.Spec.Ingress = nil
	if err := c.Update(context.Background(), of); err != nil {
		t.Fatal(err)
	}
	reconcileOnce(t, r)
	gone := &unstructured.Unstructured{}
	gone.SetGroupVersionKind(routeGVK)
	notFound(t, c, gone, "of")
}

func TestClearingIngressLeavesForeignIngressAlone(t *testing.T) {
	foreign := &networkingv1.Ingress{ObjectMeta: metav1.ObjectMeta{Name: "of", Namespace: "ns"}}
	r, c := newReconciler(t, false, newOF(nil), foreign)
	reconcileOnce(t, r)
	get(t, c, &networkingv1.Ingress{}, "of")
}

func TestRouteCopiesTLSSecret(t *testing.T) {
	tls := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: tlsName, Namespace: "ns"},
		Data: map[string][]byte{
			corev1.TLSCertKey: []byte("CRT"), corev1.TLSPrivateKeyKey: []byte("KEY"), "ca.crt": []byte("CA"),
		},
	}
	r, c := newReconciler(t, true, newOF(func(o *v1alpha1.OpenFlake) {
		o.Spec.Ingress = &v1alpha1.IngressSpec{Host: testHost, TLSSecretName: tlsName}
	}), tls)
	reconcileOnce(t, r)
	route := &unstructured.Unstructured{}
	route.SetGroupVersionKind(routeGVK)
	get(t, c, route, "of")
	for field, want := range map[string]string{"certificate": "CRT", "key": "KEY", "caCertificate": "CA"} {
		if got, _, _ := unstructured.NestedString(route.Object, "spec", tlsName, field); got != want {
			t.Errorf("tls.%s = %q, want %q", field, got, want)
		}
	}
}

func TestRouteWithMalformedTLSSecretIsInvalidSpec(t *testing.T) {
	tls := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: tlsName, Namespace: "ns"}}
	r, c := newReconciler(t, true, newOF(func(o *v1alpha1.OpenFlake) {
		o.Spec.Ingress = &v1alpha1.IngressSpec{Host: testHost, TLSSecretName: tlsName}
	}), tls)
	reconcileOnce(t, r)
	if cond := condition(t, c, CondReconciled); cond == nil || cond.Reason != reasonInvalidSpec {
		t.Errorf("unexpected condition: %+v", cond)
	}
}

func TestZeroReplicasIsNotAvailable(t *testing.T) {
	zero := int32(0)
	d := &appsv1.Deployment{Spec: appsv1.DeploymentSpec{Replicas: &zero}}
	if deploymentReady(d) {
		t.Error("a scaled-to-zero Deployment must not be ready")
	}
}

func TestDatabaseFlavorIsImmutable(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	sts := get(t, c, &appsv1.StatefulSet{}, "of-postgres")
	if sts.Annotations[annotationFlavor] != string(v1alpha1.DatabaseFlavorUpstream) {
		t.Fatalf("flavor annotation = %q", sts.Annotations[annotationFlavor])
	}

	of := get(t, c, &v1alpha1.OpenFlake{}, "of")
	of.Spec.Database.Flavor = v1alpha1.DatabaseFlavorSCLorg
	if err := c.Update(context.Background(), of); err != nil {
		t.Fatal(err)
	}
	reconcileOnce(t, r)
	cond := condition(t, c, CondReconciled)
	if cond == nil || cond.Reason != reasonInvalidSpec || !strings.Contains(cond.Message, "cannot change") {
		t.Errorf("unexpected condition: %+v", cond)
	}
	if got := get(t, c, &appsv1.StatefulSet{}, "of-postgres").Spec.Template.Spec.Containers[0].Image; got != defaultPostgresImage {
		t.Errorf("image changed to %s despite rejection", got)
	}
}

func TestUpstreamFlavorRejectedOnOpenShift(t *testing.T) {
	r, c := newReconciler(t, true, newOF(func(o *v1alpha1.OpenFlake) {
		o.Spec.Database.Flavor = v1alpha1.DatabaseFlavorUpstream
	}))
	reconcileOnce(t, r)
	if cond := condition(t, c, CondReconciled); cond == nil || cond.Reason != reasonInvalidSpec {
		t.Errorf("unexpected condition: %+v", cond)
	}
	notFound(t, c, &appsv1.StatefulSet{}, "of-postgres")
}

func TestDatabaseStorageDriftIsReported(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	if cond := condition(t, c, CondDatabaseStorage); cond == nil || cond.Status != metav1.ConditionTrue {
		t.Fatalf("expected InSync: %+v", cond)
	}
	of := get(t, c, &v1alpha1.OpenFlake{}, "of")
	of.Spec.Database.StorageSize = resource.MustParse("20Gi")
	of.Spec.Database.StorageClassName = new("fast")
	if err := c.Update(context.Background(), of); err != nil {
		t.Fatal(err)
	}
	reconcileOnce(t, r)
	if cond := condition(t, c, CondDatabaseStorage); cond == nil || cond.Status != metav1.ConditionFalse || cond.Reason != reasonImmutable {
		t.Errorf("expected Immutable: %+v", cond)
	}
}

func TestBackendWaitsForDatabase(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	init := get(t, c, &appsv1.Deployment{}, "of-backend").Spec.Template.Spec.InitContainers
	if len(init) != 1 || init[0].Image != defaultPostgresImage ||
		!strings.Contains(init[0].Command[2], "pg_isready -h of-postgres") {
		t.Errorf("unexpected init containers: %+v", init)
	}
}

func ctrlRequest() ctrl.Request {
	return ctrl.Request{NamespacedName: types.NamespacedName{Name: "of", Namespace: "ns"}}
}

func TestAttachmentsStorageDriftIsReported(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	if cond := condition(t, c, CondAttachmentsStorage); cond == nil || cond.Status != metav1.ConditionTrue {
		t.Fatalf("expected InSync: %+v", cond)
	}
	of := get(t, c, &v1alpha1.OpenFlake{}, "of")
	of.Spec.Attachments.StorageSize = resource.MustParse("50Gi")
	if err := c.Update(context.Background(), of); err != nil {
		t.Fatal(err)
	}
	reconcileOnce(t, r)
	if cond := condition(t, c, CondAttachmentsStorage); cond == nil || cond.Status != metav1.ConditionFalse {
		t.Errorf("expected Immutable: %+v", cond)
	}
}

func TestAttachmentsStorageConditionAbsentWithExistingClaim(t *testing.T) {
	r, c := newReconciler(t, false, newOF(func(o *v1alpha1.OpenFlake) { o.Spec.Attachments.ExistingClaim = sharedClaim }))
	reconcileOnce(t, r)
	if cond := condition(t, c, CondAttachmentsStorage); cond != nil {
		t.Errorf("unexpected condition: %+v", cond)
	}
}

type fakeDiscovery struct {
	discovery.DiscoveryInterface
	err error
}

func (f fakeDiscovery) ServerResourcesForGroupVersion(string) (*metav1.APIResourceList, error) {
	return nil, f.err
}

func TestDetectRouteOnlyTreatsNotFoundAsAbsent(t *testing.T) {
	notFoundErr := apierrors.NewNotFound(schema.GroupResource{Group: "route.openshift.io"}, "v1")
	if got, err := DetectRoute(fakeDiscovery{err: notFoundErr}); err != nil || got {
		t.Errorf("not found: got %v, %v; want false, nil", got, err)
	}
	if got, err := DetectRoute(fakeDiscovery{}); err != nil || !got {
		t.Errorf("served: got %v, %v; want true, nil", got, err)
	}
	if _, err := DetectRoute(fakeDiscovery{err: errors.New("connection refused")}); err == nil {
		t.Error("a transient error must be returned, not read as no Routes")
	}
}
