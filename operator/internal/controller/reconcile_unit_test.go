package controller

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

const testHost = "itsm.example.com"

func newOF(mut func(*v1alpha1.OpenFlake)) *v1alpha1.OpenFlake {
	of := &v1alpha1.OpenFlake{
		ObjectMeta: metav1.ObjectMeta{Name: "of", Namespace: "ns"},
		Spec:       v1alpha1.OpenFlakeSpec{Version: "v1.2.3"},
	}
	if mut != nil {
		mut(of)
	}
	return of
}

func newReconciler(t *testing.T, route bool, objs ...client.Object) (*OpenFlakeReconciler, client.Client) {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&v1alpha1.OpenFlake{}).WithObjects(objs...).Build()
	return &OpenFlakeReconciler{Client: c, Scheme: scheme, RouteAvailable: route}, c
}

func reconcileOnce(t *testing.T, r *OpenFlakeReconciler) {
	t.Helper()
	if _, err := r.Reconcile(context.Background(),
		ctrl.Request{NamespacedName: types.NamespacedName{Name: "of", Namespace: "ns"}}); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
}

func get[T client.Object](t *testing.T, c client.Client, obj T, name string) T {
	t.Helper()
	if err := c.Get(context.Background(), types.NamespacedName{Name: name, Namespace: "ns"}, obj); err != nil {
		t.Fatalf("get %T %s: %v", obj, name, err)
	}
	return obj
}

func envMap(env []corev1.EnvVar) map[string]corev1.EnvVar {
	m := map[string]corev1.EnvVar{}
	for _, e := range env {
		m[e.Name] = e
	}
	return m
}

func TestReconcileCreatesAllResources(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)

	be := get(t, c, &appsv1.Deployment{}, "of-backend")
	if got := be.Spec.Template.Spec.Containers[0].Image; got != "quay.io/zleblanc/openflake-backend:v1.2.3" {
		t.Errorf("backend image = %s", got)
	}
	fe := get(t, c, &appsv1.Deployment{}, "of-frontend")
	if got := envMap(fe.Spec.Template.Spec.Containers[0].Env)["OPENFLAKE_BACKEND_HOST"].Value; got != "of-backend.ns.svc.cluster.local" {
		t.Errorf("OPENFLAKE_BACKEND_HOST = %q", got)
	}
	get(t, c, &appsv1.StatefulSet{}, "of-postgres")
	get(t, c, &corev1.PersistentVolumeClaim{}, "of-attachments")
	get(t, c, &corev1.Service{}, "of-backend")

	got := get(t, c, &v1alpha1.OpenFlake{}, "of")
	if !meta.IsStatusConditionTrue(got.Status.Conditions, CondReconciled) {
		t.Errorf("Reconciled not true: %+v", got.Status.Conditions)
	}
	if meta.IsStatusConditionTrue(got.Status.Conditions, CondAvailable) {
		t.Error("Available must be false until workloads are ready")
	}
}

func TestAttachmentsPVCHasNoOwnerReference(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	if pvc := get(t, c, &corev1.PersistentVolumeClaim{}, "of-attachments"); len(pvc.OwnerReferences) != 0 {
		t.Errorf("attachments PVC must outlive the OpenFlake, got owners %v", pvc.OwnerReferences)
	}
}

func TestCredentialsAreGeneratedOnceAndNotRotated(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	first := get(t, c, &corev1.Secret{}, "of-credentials").DeepCopy()
	for _, k := range []string{keyPostgresPassword, keySecretKey, keyAdminPassword} {
		if len(first.Data[k]) == 0 {
			t.Fatalf("key %s not generated", k)
		}
	}
	reconcileOnce(t, r)
	second := get(t, c, &corev1.Secret{}, "of-credentials")
	for _, k := range []string{keyPostgresPassword, keySecretKey, keyAdminPassword} {
		if string(first.Data[k]) != string(second.Data[k]) {
			t.Errorf("key %s was rotated", k)
		}
	}
}

func TestUserEnvOverridesDerivedEnv(t *testing.T) {
	r, _ := newReconciler(t, false)
	of := newOF(func(o *v1alpha1.OpenFlake) {
		o.Spec.Backend.Env = []corev1.EnvVar{
			{Name: "BASE_URL", Value: "https://custom"},
			{Name: "LOG_LEVEL", Value: "DEBUG"},
		}
	})
	env := r.backendEnv(of)
	seen := map[string]int{}
	for _, e := range env {
		seen[e.Name]++
	}
	for name, n := range seen {
		if n != 1 {
			t.Errorf("env %s appears %d times", name, n)
		}
	}
	m := envMap(env)
	if m["BASE_URL"].Value != "https://custom" || m["LOG_LEVEL"].Value != "DEBUG" {
		t.Errorf("user env not applied: %+v", m)
	}
	if m["CORS_ORIGINS"].Value == "" {
		t.Error("CORS_ORIGINS should still be derived")
	}
}

func TestPostgresPasswordPrecedesDatabaseURL(t *testing.T) {
	r, _ := newReconciler(t, false)
	idx := map[string]int{}
	for i, e := range r.backendEnv(newOF(nil)) {
		idx[e.Name] = i
	}
	// $(VAR) expansion only sees earlier variables.
	if idx["POSTGRES_PASSWORD"] >= idx["DATABASE_URL"] {
		t.Errorf("POSTGRES_PASSWORD (%d) must precede DATABASE_URL (%d)", idx["POSTGRES_PASSWORD"], idx["DATABASE_URL"])
	}
}

func TestValidateRejectsMultiReplicaRWO(t *testing.T) {
	multi := func(o *v1alpha1.OpenFlake) { o.Spec.Backend.Replicas = ptr.To[int32](2) }
	if err := validate(newOF(multi)); err == nil {
		t.Error("expected error for 2 replicas on ReadWriteOnce attachments")
	}
	rwx := func(o *v1alpha1.OpenFlake) {
		multi(o)
		o.Spec.Attachments.AccessMode = corev1.ReadWriteMany
	}
	if err := validate(newOF(rwx)); err != nil {
		t.Errorf("RWX should be accepted: %v", err)
	}
	claim := func(o *v1alpha1.OpenFlake) {
		multi(o)
		o.Spec.Attachments.ExistingClaim = "shared"
	}
	if err := validate(newOF(claim)); err != nil {
		t.Errorf("existing claim should be accepted: %v", err)
	}
}

func TestInvalidSpecSetsConditionAndCreatesNothing(t *testing.T) {
	r, c := newReconciler(t, false, newOF(func(o *v1alpha1.OpenFlake) {
		o.Spec.Backend.Replicas = ptr.To[int32](3)
	}))
	reconcileOnce(t, r)
	got := get(t, c, &v1alpha1.OpenFlake{}, "of")
	cond := meta.FindStatusCondition(got.Status.Conditions, CondReconciled)
	if cond == nil || cond.Status != metav1.ConditionFalse || cond.Reason != "InvalidSpec" {
		t.Errorf("unexpected condition: %+v", cond)
	}
	if err := c.Get(context.Background(), types.NamespacedName{Name: "of-backend", Namespace: "ns"}, &appsv1.Deployment{}); err == nil {
		t.Error("no workloads should be created for an invalid spec")
	}
}

func TestIngressVersusRoute(t *testing.T) {
	withIngress := func(o *v1alpha1.OpenFlake) {
		o.Spec.Ingress = &v1alpha1.IngressSpec{Host: testHost, TLSSecretName: "tls"}
	}

	r, c := newReconciler(t, false, newOF(withIngress))
	reconcileOnce(t, r)
	ing := get(t, c, &networkingv1.Ingress{}, "of")
	if ing.Spec.Rules[0].Host != testHost || len(ing.Spec.TLS) != 1 {
		t.Errorf("unexpected ingress: %+v", ing.Spec)
	}
	if u := get(t, c, &v1alpha1.OpenFlake{}, "of").Status.URL; u != "https://itsm.example.com" {
		t.Errorf("status.url = %q", u)
	}

	r, c = newReconciler(t, true, newOF(withIngress))
	reconcileOnce(t, r)
	if err := c.Get(context.Background(), types.NamespacedName{Name: "of", Namespace: "ns"}, &networkingv1.Ingress{}); err == nil {
		t.Error("no Ingress expected when Routes are available")
	}
	route := &unstructured.Unstructured{}
	route.SetGroupVersionKind(routeGVK)
	get(t, c, route, "of")
	if host, _, _ := unstructured.NestedString(route.Object, "spec", "host"); host != testHost {
		t.Errorf("route host = %q", host)
	}
}

func TestPublicURLWithoutTLSIsHTTP(t *testing.T) {
	r, _ := newReconciler(t, false)
	of := newOF(func(o *v1alpha1.OpenFlake) { o.Spec.Ingress = &v1alpha1.IngressSpec{Host: "h"} })
	if got := r.publicURL(of); got != "http://h" {
		t.Errorf("publicURL = %q", got)
	}
}

func TestReadyWhenAllWorkloadsAvailable(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)

	ctx := context.Background()
	for _, n := range []string{"of-backend", "of-frontend"} {
		d := get(t, c, &appsv1.Deployment{}, n)
		d.Status = appsv1.DeploymentStatus{ObservedGeneration: d.Generation, UpdatedReplicas: 1, AvailableReplicas: 1}
		if err := c.Status().Update(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	sts := get(t, c, &appsv1.StatefulSet{}, "of-postgres")
	sts.Status.ReadyReplicas = 1
	if err := c.Status().Update(ctx, sts); err != nil {
		t.Fatal(err)
	}

	reconcileOnce(t, r)
	got := get(t, c, &v1alpha1.OpenFlake{}, "of")
	if !meta.IsStatusConditionTrue(got.Status.Conditions, CondAvailable) {
		t.Errorf("expected Available=True: %+v", got.Status.Conditions)
	}
	if got.Status.ObservedVersion != "v1.2.3" {
		t.Errorf("observedVersion = %q", got.Status.ObservedVersion)
	}
}

func TestBackendHostHonoursClusterDomain(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	r.ClusterDomain = "example.internal"
	reconcileOnce(t, r)
	fe := get(t, c, &appsv1.Deployment{}, "of-frontend")
	if got := envMap(fe.Spec.Template.Spec.Containers[0].Env)["OPENFLAKE_BACKEND_HOST"].Value; got != "of-backend.ns.svc.example.internal" {
		t.Errorf("OPENFLAKE_BACKEND_HOST = %q", got)
	}
}
