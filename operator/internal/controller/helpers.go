package controller

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

const (
	defaultRegistry      = "quay.io/zleblanc"
	defaultPostgresImage = "docker.io/library/postgres:16-alpine"
	defaultSCLorgImage   = "quay.io/sclorg/postgresql-16-c9s"
	defaultStorageSize   = "5Gi"
	defaultAdminUser     = "admin"

	// ManagedBy labels every operator-created object (and scopes the Secret cache).
	ManagedBy = "openflake-operator"

	backendPort  = 8000
	frontendPort = 8080
	postgresPort = 5432

	portNameHTTP     = "http"
	portNamePostgres = "postgres"
	envPostgresPass  = "POSTGRES_PASSWORD"
	volAttachments   = "attachments"

	// Keys in the generated credentials Secret.
	keyPostgresPassword = "postgres-password"
	keySecretKey        = "secret-key"
	keyAdminPassword    = "admin-password"
)

// Resource names derived from the OpenFlake name.
func credentialsName(of *v1alpha1.OpenFlake) string { return of.Name + "-credentials" }
func postgresName(of *v1alpha1.OpenFlake) string    { return of.Name + "-postgres" }
func backendName(of *v1alpha1.OpenFlake) string     { return of.Name + "-backend" }
func frontendName(of *v1alpha1.OpenFlake) string    { return of.Name + "-frontend" }
func attachmentsName(of *v1alpha1.OpenFlake) string { return of.Name + "-attachments" }

// postgresDataClaim is the PVC the StatefulSet's "data" claim template creates
// for its only pod.
func postgresDataClaim(of *v1alpha1.OpenFlake) string { return "data-" + postgresName(of) + "-0" }

// selectorLabels are immutable once a workload exists; keep them minimal.
func selectorLabels(of *v1alpha1.OpenFlake, component string) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":      "openflake",
		"app.kubernetes.io/instance":  of.Name,
		"app.kubernetes.io/component": component,
	}
}

func objectLabels(of *v1alpha1.OpenFlake, component string) map[string]string {
	l := selectorLabels(of, component)
	l["app.kubernetes.io/managed-by"] = ManagedBy
	l["app.kubernetes.io/version"] = of.Spec.Version
	return l
}

func registry(of *v1alpha1.OpenFlake) string {
	if of.Spec.ImageRegistry != "" {
		return of.Spec.ImageRegistry
	}
	return defaultRegistry
}

// componentImage returns the override if set, else registry/name:version.
func componentImage(of *v1alpha1.OpenFlake, override, name string) string {
	if override != "" {
		return override
	}
	return fmt.Sprintf("%s/%s:%s", registry(of), name, of.Spec.Version)
}

func replicasOrDefault(r *int32) *int32 {
	if r != nil {
		return r
	}
	return ptr.To[int32](1)
}

func quantityOrDefault(q resource.Quantity) resource.Quantity {
	if q.IsZero() {
		return resource.MustParse(defaultStorageSize)
	}
	return q
}

func randomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// openShift reports whether the cluster is OpenShift. Route availability is
// the detection signal (ADR 0007).
func (r *OpenFlakeReconciler) openShift() bool { return r.RouteAvailable }

// podSecurity returns the pod hardening for a workload. Pods always run as
// non-root. On OpenShift no UID/GID/fsGroup is set so restricted-v2 assigns
// them; elsewhere the image's own UID is pinned and fsGroup makes volumes
// writable (ADR 0007).
func (r *OpenFlakeReconciler) podSecurity(uid, gid, fsGroup int64) *corev1.PodSecurityContext {
	sc := &corev1.PodSecurityContext{
		RunAsNonRoot:   new(true),
		SeccompProfile: &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
	}
	if !r.openShift() {
		sc.RunAsUser, sc.RunAsGroup, sc.FSGroup = &uid, &gid, &fsGroup
	}
	return sc
}

// containerSecurity drops all capabilities and forbids privilege escalation.
func containerSecurity() *corev1.SecurityContext {
	return &corev1.SecurityContext{
		AllowPrivilegeEscalation: new(false),
		Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
	}
}

// apply creates or updates obj, owned by of. mutate sets the desired state and
// receives the live object when it already exists.
func (r *OpenFlakeReconciler) apply(
	ctx context.Context, of *v1alpha1.OpenFlake, obj client.Object, mutate func() error,
) error {
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, obj, func() error {
		if err := mutate(); err != nil {
			return err
		}
		return controllerutil.SetControllerReference(of, obj, r.Scheme)
	})
	return err
}

// applyRetained is apply without an owner reference, for user data that must
// survive deletion of the OpenFlake (e.g. the attachments PVC).
func (r *OpenFlakeReconciler) applyRetained(ctx context.Context, obj client.Object, mutate func() error) error {
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, obj, mutate)
	return err
}

func isNew(obj client.Object) bool { return obj.GetResourceVersion() == "" }
