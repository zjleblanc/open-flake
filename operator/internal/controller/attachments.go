package controller

import (
	"context"

	corev1 "k8s.io/api/core/v1"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

// attachmentsClaim returns the PVC name the backend should mount.
func attachmentsClaim(of *v1alpha1.OpenFlake) string {
	if of.Spec.Attachments.ExistingClaim != "" {
		return of.Spec.Attachments.ExistingClaim
	}
	return attachmentsName(of)
}

func attachmentsAccessMode(of *v1alpha1.OpenFlake) corev1.PersistentVolumeAccessMode {
	if m := of.Spec.Attachments.AccessMode; m != "" {
		return m
	}
	return corev1.ReadWriteOnce
}

// reconcileAttachments creates the attachments PVC unless an existing claim is
// referenced. PVC specs are immutable, so it is only populated on creation. The
// PVC is deliberately not garbage-collected with the OpenFlake (no owner
// reference) to protect user data.
func (r *OpenFlakeReconciler) reconcileAttachments(ctx context.Context, of *v1alpha1.OpenFlake) error {
	if of.Spec.Attachments.ExistingClaim != "" {
		return nil
	}
	pvc := &corev1.PersistentVolumeClaim{}
	pvc.Name, pvc.Namespace = attachmentsName(of), of.Namespace
	return r.applyRetained(ctx, pvc, func() error {
		pvc.Labels = objectLabels(of, "attachments")
		if !isNew(pvc) {
			return nil
		}
		pvc.Spec = corev1.PersistentVolumeClaimSpec{
			AccessModes:      []corev1.PersistentVolumeAccessMode{attachmentsAccessMode(of)},
			StorageClassName: of.Spec.Attachments.StorageClassName,
			Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{
				corev1.ResourceStorage: quantityOrDefault(of.Spec.Attachments.StorageSize),
			}},
		}
		return nil
	})
}
