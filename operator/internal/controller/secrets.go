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
		for _, key := range []string{keyPostgresPassword, keySecretKey, keyAdminPassword} {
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

func secretKeyRef(name, key string) *corev1.EnvVarSource {
	return &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: name}, Key: key,
	}}
}
