package controller

import (
	"context"

	corev1 "k8s.io/api/core/v1"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

// reconcileCredentials creates the credentials Secret and fills any missing key
// with a random value. Existing values are never rotated.
func (r *OpenFlakeReconciler) reconcileCredentials(ctx context.Context, of *v1alpha1.OpenFlake) error {
	sec := &corev1.Secret{}
	sec.Name, sec.Namespace = credentialsName(of), of.Namespace
	return r.apply(ctx, of, sec, func() error {
		sec.Labels = objectLabels(of, "credentials")
		if sec.Data == nil {
			sec.Data = map[string][]byte{}
		}
		for _, key := range generatedKeys(of) {
			if len(sec.Data[key]) > 0 {
				continue
			}
			v, err := randomHex(24)
			if err != nil {
				return err
			}
			sec.Data[key] = []byte(v)
		}
		return nil
	})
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
