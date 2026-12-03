package controller

import (
	"context"
	"fmt"
	"slices"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

// reconcileCredentials creates the credentials Secret and fills any missing key
// with a random value. Existing values are never rotated.
//
// The Secret has the same lifetime as the retained Postgres volume: it carries
// no owner reference, because the database password is only applied when the
// data directory is initialised and the admin user is only seeded once. A new
// random value for an existing volume would lock the database out. So when the
// volume already exists and a generated key is missing, reconciliation stops
// until the user restores the Secret (or deletes the PVC).
func (r *OpenFlakeReconciler) reconcileCredentials(ctx context.Context, of *v1alpha1.OpenFlake) error {
	sec := &corev1.Secret{}
	sec.Name, sec.Namespace = credentialsName(of), of.Namespace
	return r.applyRetained(ctx, sec, func() error {
		sec.Labels = objectLabels(of, "credentials")
		// Secrets created before they were retained carry an owner reference
		// that would delete them with the OpenFlake.
		sec.OwnerReferences = slices.DeleteFunc(sec.OwnerReferences, func(o metav1.OwnerReference) bool {
			return o.UID == of.UID
		})
		if sec.Data == nil {
			sec.Data = map[string][]byte{}
		}
		var missing []string
		for _, key := range generatedKeys(of) {
			if len(sec.Data[key]) == 0 {
				missing = append(missing, key)
			}
		}
		if len(missing) == 0 {
			return nil
		}
		if err := r.refuseGenerationOverData(ctx, of, missing); err != nil {
			return err
		}
		for _, key := range missing {
			v, err := randomHex(24)
			if err != nil {
				return err
			}
			sec.Data[key] = []byte(v)
		}
		return nil
	})
}

// refuseGenerationOverData returns a specError when the retained Postgres
// volume exists, so generated credentials are never replaced behind it.
func (r *OpenFlakeReconciler) refuseGenerationOverData(
	ctx context.Context, of *v1alpha1.OpenFlake, missing []string,
) error {
	pvc := &corev1.PersistentVolumeClaim{}
	err := r.Get(ctx, client.ObjectKey{Name: postgresDataClaim(of), Namespace: of.Namespace}, pvc)
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return &specError{
		Reason: "CredentialsMissing",
		Message: fmt.Sprintf("database volume %s already exists but Secret %s is missing %v: "+
			"restore the Secret, or delete the PVC to start with an empty database",
			pvc.Name, credentialsName(of), missing),
		RequeueAfter: time.Minute,
	}
}

// generatedKeys lists the credentials the operator must generate: those the
// user did not supply through a secret reference.
func generatedKeys(of *v1alpha1.OpenFlake) []string {
	var keys []string
	if of.Spec.Database.PasswordSecretRef == nil {
		keys = append(keys, keyPostgresPassword)
	}
	if of.Spec.SecretKeySecretRef == nil {
		keys = append(keys, keySecretKey)
	}
	if of.Spec.Admin.PasswordSecretRef == nil {
		keys = append(keys, keyAdminPassword)
	}
	return keys
}

// credentialSource prefers the user's reference over the generated key.
func credentialSource(of *v1alpha1.OpenFlake, ref *corev1.SecretKeySelector, generatedKey string) *corev1.EnvVarSource {
	if ref != nil {
		return &corev1.EnvVarSource{SecretKeyRef: ref}
	}
	return secretKeyRef(credentialsName(of), generatedKey)
}

func postgresPasswordSource(of *v1alpha1.OpenFlake) *corev1.EnvVarSource {
	return credentialSource(of, of.Spec.Database.PasswordSecretRef, keyPostgresPassword)
}

func secretKeySource(of *v1alpha1.OpenFlake) *corev1.EnvVarSource {
	return credentialSource(of, of.Spec.SecretKeySecretRef, keySecretKey)
}

func adminPasswordSource(of *v1alpha1.OpenFlake) *corev1.EnvVarSource {
	return credentialSource(of, of.Spec.Admin.PasswordSecretRef, keyAdminPassword)
}

func secretKeyRef(name, key string) *corev1.EnvVarSource {
	return &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: name}, Key: key,
	}}
}
