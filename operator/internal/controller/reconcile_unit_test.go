package controller

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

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

func TestDatabaseURLIsLeftToTheEntrypoint(t *testing.T) {
	r, _ := newReconciler(t, false)
	m := envMap(r.backendEnv(newOF(nil)))
	if _, ok := m["DATABASE_URL"]; ok {
		t.Error("DATABASE_URL must not embed the password; the entrypoint builds it")
	}
	if m["POSTGRES_PASSWORD"].ValueFrom == nil || m["OPENFLAKE_DB_HOST"].Value != "of-postgres" {
		t.Errorf("entrypoint inputs missing: %+v", m)
	}
}

func TestValidateRejectsMultiReplicaRWO(t *testing.T) {
	multi := func(o *v1alpha1.OpenFlake) { o.Spec.Backend.Replicas = ptr.To[int32](2) }
	if err := (&OpenFlakeReconciler{}).validate(newOF(multi)); err == nil {
		t.Error("expected error for 2 replicas on ReadWriteOnce attachments")
	}
	rwx := func(o *v1alpha1.OpenFlake) {
		multi(o)
		o.Spec.Attachments.AccessMode = corev1.ReadWriteMany
	}
	if err := (&OpenFlakeReconciler{}).validate(newOF(rwx)); err != nil {
		t.Errorf("RWX should be accepted: %v", err)
	}
	claim := func(o *v1alpha1.OpenFlake) {
		multi(o)
		o.Spec.Attachments.ExistingClaim = sharedClaim
	}
	if err := (&OpenFlakeReconciler{}).validate(newOF(claim)); err != nil {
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
	if cond == nil || cond.Status != metav1.ConditionFalse || cond.Reason != reasonInvalidSpec {
		t.Errorf("unexpected condition: %+v", cond)
	}
	if err := c.Get(context.Background(), types.NamespacedName{Name: "of-backend", Namespace: "ns"}, &appsv1.Deployment{}); err == nil {
		t.Error("no workloads should be created for an invalid spec")
	}
}

func TestIngressVersusRoute(t *testing.T) {
	withIngress := func(o *v1alpha1.OpenFlake) {
		o.Spec.Ingress = &v1alpha1.IngressSpec{Host: testHost, TLSSecretName: tlsName}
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

	tlsSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: tlsName, Namespace: "ns"},
		Data:       map[string][]byte{corev1.TLSCertKey: []byte("crt"), corev1.TLSPrivateKeyKey: []byte("key")},
	}
	r, c = newReconciler(t, true, newOF(withIngress), tlsSecret)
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

func secretRef(name, key string) *corev1.SecretKeySelector {
	return &corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: name}, Key: key}
}

func TestUserSecretRefsReplaceGeneratedCredentials(t *testing.T) {
	r, c := newReconciler(t, false, newOF(func(o *v1alpha1.OpenFlake) {
		o.Spec.SecretKeySecretRef = secretRef("my-secrets", "token-key")
		o.Spec.Database.PasswordSecretRef = secretRef("my-secrets", "db-pass")
		o.Spec.Admin.PasswordSecretRef = secretRef("my-secrets", "admin-pass")
	}))
	reconcileOnce(t, r)

	// Nothing left to generate, so no generated key may exist.
	gen := get(t, c, &corev1.Secret{}, "of-credentials")
	if len(gen.Data) != 0 {
		t.Errorf("no keys should be generated when all are referenced, got %v", gen.Data)
	}

	be := get(t, c, &appsv1.Deployment{}, "of-backend")
	env := envMap(be.Spec.Template.Spec.Containers[0].Env)
	for name, want := range map[string]string{
		"SECRET_KEY": "token-key", envPostgresPass: "db-pass", "ADMIN_PASSWORD": "admin-pass",
	} {
		ref := env[name].ValueFrom
		if ref == nil || ref.SecretKeyRef.Name != "my-secrets" || ref.SecretKeyRef.Key != want {
			t.Errorf("%s source = %+v, want my-secrets/%s", name, ref, want)
		}
	}

	sts := get(t, c, &appsv1.StatefulSet{}, "of-postgres")
	pg := envMap(sts.Spec.Template.Spec.Containers[0].Env)[envPostgresPass].ValueFrom
	if pg == nil || pg.SecretKeyRef.Key != "db-pass" {
		t.Errorf("postgres password source = %+v", pg)
	}
}

func TestOnlyUnreferencedCredentialsAreGenerated(t *testing.T) {
	r, c := newReconciler(t, false, newOF(func(o *v1alpha1.OpenFlake) {
		o.Spec.Admin.PasswordSecretRef = secretRef("mine", "pw")
	}))
	reconcileOnce(t, r)
	gen := get(t, c, &corev1.Secret{}, "of-credentials")
	if len(gen.Data[keyAdminPassword]) != 0 {
		t.Error("admin password must not be generated when referenced")
	}
	if len(gen.Data[keyPostgresPassword]) == 0 || len(gen.Data[keySecretKey]) == 0 {
		t.Errorf("unreferenced credentials must be generated, got %v", gen.Data)
	}
}

func TestDatabaseFlavorDefaultsByPlatform(t *testing.T) {
	cases := []struct {
		name      string
		openshift bool
		flavor    v1alpha1.DatabaseFlavor
		image     string
		envKey    string
		mount     string
	}{
		{"kubernetes", false, "", defaultPostgresImage, "POSTGRES_PASSWORD", "/var/lib/postgresql/data"},
		{"openshift", true, "", defaultSCLorgImage, "POSTGRESQL_PASSWORD", "/var/lib/pgsql/data"},
		{"explicit sclorg on kubernetes", false, v1alpha1.DatabaseFlavorSCLorg, defaultSCLorgImage, "POSTGRESQL_PASSWORD", "/var/lib/pgsql/data"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, c := newReconciler(t, tc.openshift, newOF(func(o *v1alpha1.OpenFlake) { o.Spec.Database.Flavor = tc.flavor }))
			reconcileOnce(t, r)
			ct := get(t, c, &appsv1.StatefulSet{}, "of-postgres").Spec.Template.Spec.Containers[0]
			if ct.Image != tc.image {
				t.Errorf("image = %s, want %s", ct.Image, tc.image)
			}
			if _, ok := envMap(ct.Env)[tc.envKey]; !ok {
				t.Errorf("env %s missing: %+v", tc.envKey, ct.Env)
			}
			if ct.VolumeMounts[0].MountPath != tc.mount {
				t.Errorf("mount = %s, want %s", ct.VolumeMounts[0].MountPath, tc.mount)
			}
		})
	}
}

func TestSecurityContexts(t *testing.T) {
	workloads := func(t *testing.T, c client.Client) map[string]corev1.PodSpec {
		return map[string]corev1.PodSpec{
			"backend":  get(t, c, &appsv1.Deployment{}, "of-backend").Spec.Template.Spec,
			"frontend": get(t, c, &appsv1.Deployment{}, "of-frontend").Spec.Template.Spec,
			"postgres": get(t, c, &appsv1.StatefulSet{}, "of-postgres").Spec.Template.Spec,
		}
	}
	for _, openshift := range []bool{false, true} {
		r, c := newReconciler(t, openshift, newOF(nil))
		reconcileOnce(t, r)
		for name, spec := range workloads(t, c) {
			sc, ct := spec.SecurityContext, spec.Containers[0].SecurityContext
			if sc.RunAsNonRoot == nil || !*sc.RunAsNonRoot {
				t.Errorf("openshift=%v %s: must run as non-root", openshift, name)
			}
			if ct.Capabilities == nil || len(ct.Capabilities.Drop) != 1 || ct.Capabilities.Drop[0] != "ALL" {
				t.Errorf("openshift=%v %s: must drop ALL capabilities", openshift, name)
			}
			if ct.AllowPrivilegeEscalation == nil || *ct.AllowPrivilegeEscalation {
				t.Errorf("openshift=%v %s: privilege escalation must be disabled", openshift, name)
			}
			// OpenShift must assign the UID/GID itself (restricted-v2 rejects fixed ones).
			fixed := sc.RunAsUser != nil || sc.RunAsGroup != nil || sc.FSGroup != nil
			if openshift && fixed {
				t.Errorf("%s: no fixed UID/GID/fsGroup on OpenShift, got %+v", name, sc)
			}
			if !openshift && (sc.RunAsUser == nil || sc.FSGroup == nil) {
				t.Errorf("%s: UID and fsGroup must be pinned on Kubernetes, got %+v", name, sc)
			}
		}
	}
}

func TestPostgresFSGroupPolicyProtectsDataPermissions(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	reconcileOnce(t, r)
	sc := get(t, c, &appsv1.StatefulSet{}, "of-postgres").Spec.Template.Spec.SecurityContext
	if sc.FSGroupChangePolicy == nil || *sc.FSGroupChangePolicy != corev1.FSGroupChangeOnRootMismatch {
		t.Errorf("fsGroupChangePolicy = %v, want OnRootMismatch", sc.FSGroupChangePolicy)
	}
}

func TestConflictRequeuesWithoutMarkingFailure(t *testing.T) {
	r, c := newReconciler(t, false, newOF(nil))
	// Every StatefulSet create loses a race, as when two writers collide.
	r.Client = interceptor.NewClient(c.(client.WithWatch), interceptor.Funcs{
		Create: func(ctx context.Context, cl client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			if _, ok := obj.(*appsv1.StatefulSet); ok {
				return apierrors.NewConflict(schema.GroupResource{Group: "apps", Resource: "statefulsets"}, obj.GetName(), nil)
			}
			return cl.Create(ctx, obj, opts...)
		},
	})

	res, err := r.Reconcile(context.Background(),
		ctrl.Request{NamespacedName: types.NamespacedName{Name: "of", Namespace: "ns"}})
	if err != nil {
		t.Fatalf("a conflict must not be returned as an error: %v", err)
	}
	if res.RequeueAfter <= 0 {
		t.Error("a conflict must requeue")
	}
	got := get(t, c, &v1alpha1.OpenFlake{}, "of")
	if cond := meta.FindStatusCondition(got.Status.Conditions, CondReconciled); cond != nil && cond.Status == metav1.ConditionFalse {
		t.Errorf("Reconciled must not flip to False on a conflict: %+v", cond)
	}
}
