package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

// frontendUID is the "nginx" user in the nginx base image.
const frontendUID = 101

func (r *OpenFlakeReconciler) reconcileFrontend(ctx context.Context, of *v1alpha1.OpenFlake) error {
	fe := of.Spec.Frontend
	labels, sel := objectLabels(of, "frontend"), selectorLabels(of, "frontend")

	svc := &corev1.Service{}
	svc.Name, svc.Namespace = frontendName(of), of.Namespace
	if err := r.apply(ctx, of, svc, func() error {
		svc.Labels = labels
		svc.Spec.Selector = sel
		svc.Spec.Ports = []corev1.ServicePort{{
			Name: portNameHTTP, Port: frontendPort, TargetPort: intstr.FromString(portNameHTTP),
		}}
		return nil
	}); err != nil {
		return err
	}

	dep := &appsv1.Deployment{}
	dep.Name, dep.Namespace = frontendName(of), of.Namespace
	return r.apply(ctx, of, dep, func() error {
		dep.Labels = labels
		dep.Spec.Replicas = replicasOrDefault(fe.Replicas)
		dep.Spec.Selector = &metav1.LabelSelector{MatchLabels: sel}
		dep.Spec.Template = corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{Labels: labels},
			Spec: corev1.PodSpec{
				ImagePullSecrets: of.Spec.ImagePullSecrets,
				SecurityContext:  r.podSecurity(frontendUID, 0, frontendUID),
				Containers: []corev1.Container{{
					Name:            "frontend",
					Image:           componentImage(of, fe.Image, "openflake-frontend"),
					SecurityContext: containerSecurity(),
					Resources:       fe.Resources,
					Ports:           []corev1.ContainerPort{{Name: portNameHTTP, ContainerPort: frontendPort}},
					// nginx's resolver ignores search domains, so use the fully qualified name.
					Env: []corev1.EnvVar{{
						Name:  "OPENFLAKE_BACKEND_HOST",
						Value: fmt.Sprintf("%s.%s.svc.%s", backendName(of), of.Namespace, r.clusterDomain()),
					}},
					ReadinessProbe: httpProbe("/", 10, 3),
					LivenessProbe:  httpProbe("/", 20, 3),
				}},
			},
		}
		return nil
	})
}
