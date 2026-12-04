package controller

import (
	"context"
	"fmt"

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

	// annotationFlavor records the flavor that initialised the data volume.
	annotationFlavor = "openflake.io/database-flavor"

	// UIDs of the database user in each flavor's image.
	upstreamPostgresUID = 70 // postgres:*-alpine
	sclorgPostgresUID   = 26 // sclorg/postgresql-*
)

// pgFlavor is the per-flavor image contract.
type pgFlavor struct {
	image     string
	dataMount string
	uid       int64
	env       func(of *v1alpha1.OpenFlake) []corev1.EnvVar
}

var pgFlavors = map[v1alpha1.DatabaseFlavor]pgFlavor{
	v1alpha1.DatabaseFlavorUpstream: {
		image:     defaultPostgresImage,
		dataMount: "/var/lib/postgresql/data",
		uid:       upstreamPostgresUID,
		env: func(of *v1alpha1.OpenFlake) []corev1.EnvVar {
			return []corev1.EnvVar{
				{Name: "POSTGRES_USER", Value: postgresUser},
				{Name: "POSTGRES_DB", Value: postgresDB},
				{Name: envPostgresPass, ValueFrom: postgresPasswordSource(of)},
				// Subdirectory avoids initdb failing on a volume's lost+found.
				{Name: "PGDATA", Value: "/var/lib/postgresql/data/pgdata"},
			}
		},
	},
	v1alpha1.DatabaseFlavorSCLorg: {
		image:     defaultSCLorgImage,
		dataMount: "/var/lib/pgsql/data",
		uid:       sclorgPostgresUID,
		env: func(of *v1alpha1.OpenFlake) []corev1.EnvVar {
			return []corev1.EnvVar{
				{Name: "POSTGRESQL_USER", Value: postgresUser},
				{Name: "POSTGRESQL_DATABASE", Value: postgresDB},
				{Name: "POSTGRESQL_PASSWORD", ValueFrom: postgresPasswordSource(of)},
			}
		},
	},
}

// databaseFlavor resolves spec.database.flavor: SCLorg on OpenShift (arbitrary
// UIDs), Upstream elsewhere (ADR 0007, ADR 0010).
func (r *OpenFlakeReconciler) databaseFlavor(of *v1alpha1.OpenFlake) v1alpha1.DatabaseFlavor {
	if f := of.Spec.Database.Flavor; f != "" {
		return f
	}
	if r.openShift() {
		return v1alpha1.DatabaseFlavorSCLorg
	}
	return v1alpha1.DatabaseFlavorUpstream
}

// reconcilePostgres creates the single-replica Postgres StatefulSet and its
// headless Service (ADR 0006).
func (r *OpenFlakeReconciler) reconcilePostgres(ctx context.Context, of *v1alpha1.OpenFlake) error {
	db := of.Spec.Database
	flavor := pgFlavors[r.databaseFlavor(of)]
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
		image = flavor.image
	}
	sts := &appsv1.StatefulSet{}
	sts.Name, sts.Namespace = postgresName(of), of.Namespace
	return r.apply(ctx, of, sts, func() error {
		sts.Labels = labels
		// The volume's layout (mount path, env names) belongs to the flavor that
		// first wrote it; the claim template is write-once, so a flavor change
		// would start the other image on files it cannot adopt.
		want := string(r.databaseFlavor(of))
		if cur := sts.Annotations[annotationFlavor]; cur != "" && cur != want {
			return &specError{Reason: reasonInvalidSpec, Message: fmt.Sprintf(
				"spec.database.flavor cannot change from %s to %s: the existing data volume was initialised by %[1]s. "+
					"Revert the flavor, or delete the OpenFlake and its data PVC to start over", cur, want)}
		}
		if sts.Annotations == nil {
			sts.Annotations = map[string]string{}
		}
		sts.Annotations[annotationFlavor] = want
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
		podSec := r.podSecurity(flavor.uid, 0, flavor.uid)
		if podSec.FSGroup != nil {
			// A recursive fsGroup chmod would add group-write to existing data
			// files, which Postgres refuses to start with.
			podSec.FSGroupChangePolicy = ptr.To(corev1.FSGroupChangeOnRootMismatch)
		}
		sts.Spec.Template = corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{Labels: labels},
			Spec: corev1.PodSpec{
				ImagePullSecrets: of.Spec.ImagePullSecrets,
				SecurityContext:  podSec,
				Containers: []corev1.Container{{
					Name:            portNamePostgres,
					Image:           image,
					SecurityContext: containerSecurity(),
					Resources:       db.Resources,
					Ports:           []corev1.ContainerPort{{Name: portNamePostgres, ContainerPort: postgresPort}},
					Env:             flavor.env(of),
					VolumeMounts:    []corev1.VolumeMount{{Name: "data", MountPath: flavor.dataMount}},
					ReadinessProbe:  pgProbe(),
					LivenessProbe:   pgProbe(),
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
