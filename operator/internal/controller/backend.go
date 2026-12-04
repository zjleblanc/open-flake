package controller

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

const (
	// backendUID is the "openflake" user baked into the backend image.
	backendUID       = 1001
	attachmentsMount = "/data/attachments"
	hierarchyMount   = "/etc/openflake/class-hierarchy"
)

// publicURL is the externally reachable URL, or "" with no ingress. Routes are
// always TLS-terminated (edge); Ingress is HTTPS only when a TLS secret is set.
func (r *OpenFlakeReconciler) publicURL(of *v1alpha1.OpenFlake) string {
	ing := of.Spec.Ingress
	if ing == nil {
		return ""
	}
	if r.RouteAvailable || ing.TLSSecretName != "" {
		return "https://" + ing.Host
	}
	return "http://" + ing.Host
}

// backendEnv builds the container env: operator-derived values first, with any
// derived name the user also sets in spec.backend.env dropped (user wins, ADR 0004).
func (r *OpenFlakeReconciler) backendEnv(of *v1alpha1.OpenFlake) []corev1.EnvVar {
	base := r.publicURL(of)
	if base == "" {
		base = fmt.Sprintf("http://%s:%d", backendName(of), backendPort)
	}
	admin := of.Spec.Admin
	adminUser := admin.Username
	if adminUser == "" {
		adminUser = defaultAdminUser
	}

	derived := []corev1.EnvVar{
		// The container entrypoint percent-encodes POSTGRES_PASSWORD into
		// DATABASE_URL from these parts. The URL is not built here because the
		// kubelet would insert a user-supplied password into it unencoded.
		{Name: envPostgresPass, ValueFrom: postgresPasswordSource(of)},
		{Name: "OPENFLAKE_DB_HOST", Value: postgresName(of)},
		{Name: "OPENFLAKE_DB_PORT", Value: strconv.Itoa(postgresPort)},
		{Name: "OPENFLAKE_DB_USER", Value: postgresUser},
		{Name: "OPENFLAKE_DB_NAME", Value: postgresDB},
		{Name: "SECRET_KEY", ValueFrom: secretKeySource(of)},
		{Name: "ADMIN_USERNAME", Value: adminUser},
		{Name: "ADMIN_PASSWORD", ValueFrom: adminPasswordSource(of)},
		{Name: "BASE_URL", Value: base},
		{Name: "CORS_ORIGINS", Value: base},
		{Name: "ATTACHMENTS_PATH", Value: attachmentsMount},
		{Name: "CMDB_HIERARCHY_EXTRA_DIR", Value: hierarchyMount},
	}
	user := map[string]bool{}
	for _, e := range of.Spec.Backend.Env {
		user[e.Name] = true
	}
	env := make([]corev1.EnvVar, 0, len(derived)+len(of.Spec.Backend.Env))
	for _, e := range derived {
		// Keep POSTGRES_PASSWORD even when overridden if the entrypoint still builds the URL.
		keepPassword := e.Name == envPostgresPass && !user["DATABASE_URL"]
		if user[e.Name] && !keepPassword {
			continue
		}
		env = append(env, e)
	}
	return append(env, of.Spec.Backend.Env...)
}

func (r *OpenFlakeReconciler) reconcileBackend(ctx context.Context, of *v1alpha1.OpenFlake) error {
	be := of.Spec.Backend
	labels, sel := objectLabels(of, "backend"), selectorLabels(of, "backend")

	svc := &corev1.Service{}
	svc.Name, svc.Namespace = backendName(of), of.Namespace
	if err := r.apply(ctx, of, svc, func() error {
		svc.Labels = labels
		svc.Spec.Selector = sel
		svc.Spec.Ports = []corev1.ServicePort{{
			Name: portNameHTTP, Port: backendPort, TargetPort: intstr.FromString(portNameHTTP),
		}}
		return nil
	}); err != nil {
		return err
	}

	volumes := []corev1.Volume{{Name: volAttachments, VolumeSource: corev1.VolumeSource{
		PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: attachmentsClaim(of)},
	}}}
	mounts := []corev1.VolumeMount{{Name: volAttachments, MountPath: attachmentsMount}}
	// Each ConfigMap is projected into one directory; keys are the file names.
	cms := append([]string(nil), be.ClassHierarchyConfigMaps...)
	slices.Sort(cms)
	if len(cms) > 0 {
		var sources []corev1.VolumeProjection
		for _, cm := range cms {
			sources = append(sources, corev1.VolumeProjection{ConfigMap: &corev1.ConfigMapProjection{
				LocalObjectReference: corev1.LocalObjectReference{Name: cm},
			}})
		}
		volumes = append(volumes, corev1.Volume{Name: "class-hierarchy", VolumeSource: corev1.VolumeSource{
			Projected: &corev1.ProjectedVolumeSource{Sources: sources},
		}})
		mounts = append(mounts, corev1.VolumeMount{Name: "class-hierarchy", MountPath: hierarchyMount, ReadOnly: true})
	}

	dep := &appsv1.Deployment{}
	dep.Name, dep.Namespace = backendName(of), of.Namespace
	return r.apply(ctx, of, dep, func() error {
		dep.Labels = labels
		dep.Spec.Replicas = replicasOrDefault(be.Replicas)
		// ReadWriteOnce cannot be mounted by the extra pod a RollingUpdate surges
		// first: at one replica maxUnavailable rounds down to 0 and maxSurge up to 1.
		// An existing claim is the caller's assertion that the volume is shared.
		if of.Spec.Attachments.ExistingClaim == "" &&
			attachmentsAccessMode(of) != corev1.ReadWriteMany {
			dep.Spec.Strategy = appsv1.DeploymentStrategy{Type: appsv1.RecreateDeploymentStrategyType}
		} else if dep.Spec.Strategy.Type == appsv1.RecreateDeploymentStrategyType {
			dep.Spec.Strategy = appsv1.DeploymentStrategy{Type: appsv1.RollingUpdateDeploymentStrategyType}
		}
		dep.Spec.Selector = &metav1.LabelSelector{MatchLabels: sel}
		dep.Spec.Template = corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{Labels: labels},
			Spec: corev1.PodSpec{
				ImagePullSecrets: of.Spec.ImagePullSecrets,
				SecurityContext:  r.podSecurity(backendUID, 0, backendUID),
				Volumes:          volumes,
				InitContainers:   []corev1.Container{r.waitForDatabase(of)},
				Containers: []corev1.Container{{
					Name:            "backend",
					Image:           componentImage(of, be.Image, "openflake-backend"),
					SecurityContext: containerSecurity(),
					Resources:       be.Resources,
					Ports:           []corev1.ContainerPort{{Name: portNameHTTP, ContainerPort: backendPort}},
					Env:             r.backendEnv(of),
					EnvFrom:         be.EnvFrom,
					VolumeMounts:    mounts,
					// Migrations run on startup (ADR 0005): allow up to 5 minutes.
					StartupProbe:   httpProbe("/health/ready", 5, 60),
					ReadinessProbe: httpProbe("/health/ready", 10, 3),
					LivenessProbe:  httpProbe("/health/live", 20, 3),
				}},
			},
		}
		return nil
	})
}

// waitForDatabase blocks until the database Service resolves and accepts
// connections. The headless Service has no DNS record until the pod is Ready,
// and the backend exits on a failed first connection, so without this the
// backend restarts once or twice on a cold start. pg_isready does not
// authenticate, so no password is needed.
func (r *OpenFlakeReconciler) waitForDatabase(of *v1alpha1.OpenFlake) corev1.Container {
	image := of.Spec.Database.Image
	if image == "" {
		image = pgFlavors[r.databaseFlavor(of)].image
	}
	return corev1.Container{
		Name:  "wait-for-database",
		Image: image,
		Command: []string{"sh", "-c", fmt.Sprintf(
			"until pg_isready -h %s -p %d -U %s -d %s; do sleep 2; done",
			postgresName(of), postgresPort, postgresUser, postgresDB)},
		SecurityContext: containerSecurity(),
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("10m"),
				corev1.ResourceMemory: resource.MustParse("16Mi"),
			},
			Limits: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("64Mi")},
		},
	}
}

func httpProbe(path string, period, failures int32) *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{
			Path: path, Port: intstr.FromString(portNameHTTP),
		}},
		PeriodSeconds: period, TimeoutSeconds: 5, FailureThreshold: failures,
	}
}
