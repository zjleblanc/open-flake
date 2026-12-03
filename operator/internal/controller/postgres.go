package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

const (
	postgresUser = "openflake"
	postgresDB   = "openflake"
	pgDataDir    = "/var/lib/postgresql/data"
)

// reconcilePostgres creates the single-replica Postgres StatefulSet and its
// headless Service (ADR 0006).
func (r *OpenFlakeReconciler) reconcilePostgres(ctx context.Context, of *v1alpha1.OpenFlake) error {
	db := of.Spec.Database
	labels, sel := objectLabels(of, "postgres"), selectorLabels(of, "postgres")

	svc := &corev1.Service{}
	svc.Name, svc.Namespace = postgresName(of), of.Namespace
	if err := r.apply(ctx, of, svc, func() error {
		svc.Labels = labels
		svc.Spec.ClusterIP = corev1.ClusterIPNone
		svc.Spec.Selector = sel
		svc.Spec.Ports = []corev1.ServicePort{{
			Name: portNamePostgres, Port: postgresPort, TargetPort: intstr.FromString(portNamePostgres),
		}}
		return nil
	}); err != nil {
		return err
	}

	image := db.Image
	if image == "" {
		image = defaultPostgresImage
	}
	sts := &appsv1.StatefulSet{}
	sts.Name, sts.Namespace = postgresName(of), of.Namespace
	return r.apply(ctx, of, sts, func() error {
		sts.Labels = labels
		if isNew(sts) {
			// Immutable after creation.
			sts.Spec.Selector = &metav1.LabelSelector{MatchLabels: sel}
			sts.Spec.ServiceName = postgresName(of)
			sts.Spec.VolumeClaimTemplates = []corev1.PersistentVolumeClaim{{
				ObjectMeta: metav1.ObjectMeta{Name: "data", Labels: labels},
				Spec: corev1.PersistentVolumeClaimSpec{
					AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
					StorageClassName: db.StorageClassName,
					Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{
						corev1.ResourceStorage: quantityOrDefault(db.StorageSize),
					}},
				},
			}}
			// Keep the data volume when the OpenFlake is deleted.
			sts.Spec.PersistentVolumeClaimRetentionPolicy = &appsv1.StatefulSetPersistentVolumeClaimRetentionPolicy{
				WhenDeleted: appsv1.RetainPersistentVolumeClaimRetentionPolicyType,
				WhenScaled:  appsv1.RetainPersistentVolumeClaimRetentionPolicyType,
			}
		}
		sts.Spec.Replicas = ptr.To[int32](1)
		sts.Spec.Template = corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{Labels: labels},
			Spec: corev1.PodSpec{
				ImagePullSecrets: of.Spec.ImagePullSecrets,
				SecurityContext:  podSecurity(),
				Containers: []corev1.Container{{
					Name:            "postgres",
					Image:           image,
					SecurityContext: containerSecurity(),
					Resources:       db.Resources,
					Ports:           []corev1.ContainerPort{{Name: portNamePostgres, ContainerPort: postgresPort}},
					Env: []corev1.EnvVar{
						{Name: "POSTGRES_USER", Value: postgresUser},
						{Name: "POSTGRES_DB", Value: postgresDB},
						{Name: envPostgresPass, ValueFrom: secretKeyRef(credentialsName(of), keyPostgresPassword)},
						// Subdirectory avoids initdb failing on a volume's lost+found.
						{Name: "PGDATA", Value: pgDataDir + "/pgdata"},
					},
					VolumeMounts:   []corev1.VolumeMount{{Name: "data", MountPath: pgDataDir}},
					ReadinessProbe: pgProbe(),
					LivenessProbe:  pgProbe(),
				}},
			},
		}
		return nil
	})
}

func pgProbe() *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{Exec: &corev1.ExecAction{
			Command: []string{"pg_isready", "-U", postgresUser, "-d", postgresDB},
		}},
		InitialDelaySeconds: 5, PeriodSeconds: 10, TimeoutSeconds: 5, FailureThreshold: 6,
	}
}
