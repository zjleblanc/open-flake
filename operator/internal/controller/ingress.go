package controller

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

var routeGVK = schema.GroupVersionKind{Group: "route.openshift.io", Version: "v1", Kind: "Route"}

// reconcileIngress exposes the frontend. It creates a Route when the cluster
// serves route.openshift.io, otherwise an Ingress (ADR 0007).
func (r *OpenFlakeReconciler) reconcileIngress(ctx context.Context, of *v1alpha1.OpenFlake) error {
	if of.Spec.Ingress == nil {
		return r.removeIngress(ctx, of)
	}
	if r.RouteAvailable {
		return r.reconcileRoute(ctx, of)
	}
	return r.reconcileK8sIngress(ctx, of)
}

// removeIngress deletes the Route (OpenShift) or Ingress (otherwise) this
// OpenFlake created once spec.ingress is cleared. Objects of the same name that
// the OpenFlake does not control are left alone.
func (r *OpenFlakeReconciler) removeIngress(ctx context.Context, of *v1alpha1.OpenFlake) error {
	var obj client.Object = &networkingv1.Ingress{}
	if r.RouteAvailable {
		route := &unstructured.Unstructured{}
		route.SetGroupVersionKind(routeGVK)
		obj = route
	}
	err := r.Get(ctx, client.ObjectKey{Name: of.Name, Namespace: of.Namespace}, obj)
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !metav1.IsControlledBy(obj, of) {
		return nil
	}
	return client.IgnoreNotFound(r.Delete(ctx, obj))
}

func (r *OpenFlakeReconciler) reconcileK8sIngress(ctx context.Context, of *v1alpha1.OpenFlake) error {
	spec := of.Spec.Ingress
	ing := &networkingv1.Ingress{}
	ing.Name, ing.Namespace = of.Name, of.Namespace
	pathType := networkingv1.PathTypePrefix
	return r.apply(ctx, of, ing, func() error {
		ing.Labels = objectLabels(of, "ingress")
		ing.Annotations = spec.Annotations
		ing.Spec.IngressClassName = spec.ClassName
		ing.Spec.Rules = []networkingv1.IngressRule{{
			Host: spec.Host,
			IngressRuleValue: networkingv1.IngressRuleValue{HTTP: &networkingv1.HTTPIngressRuleValue{
				Paths: []networkingv1.HTTPIngressPath{{
					Path: "/", PathType: &pathType,
					Backend: networkingv1.IngressBackend{Service: &networkingv1.IngressServiceBackend{
						Name: frontendName(of),
						Port: networkingv1.ServiceBackendPort{Number: frontendPort},
					}},
				}},
			}},
		}}
		ing.Spec.TLS = nil
		if spec.TLSSecretName != "" {
			ing.Spec.TLS = []networkingv1.IngressTLS{{
				Hosts: []string{spec.Host}, SecretName: spec.TLSSecretName,
			}}
		}
		return nil
	})
}

// reconcileRoute uses unstructured so no OpenShift API types are compiled in.
func (r *OpenFlakeReconciler) reconcileRoute(ctx context.Context, of *v1alpha1.OpenFlake) error {
	spec := of.Spec.Ingress
	route := &unstructured.Unstructured{}
	route.SetGroupVersionKind(routeGVK)
	route.SetName(of.Name)
	route.SetNamespace(of.Namespace)
	tls := map[string]any{
		"termination":                   "edge",
		"insecureEdgeTerminationPolicy": "Redirect",
	}
	if spec.TLSSecretName != "" {
		// A Route cannot reference a Secret, so the material is copied in.
		sec := &corev1.Secret{}
		if err := r.reader().Get(ctx, client.ObjectKey{Name: spec.TLSSecretName, Namespace: of.Namespace}, sec); err != nil {
			return fmt.Errorf("spec.ingress.tlsSecretName %q: %w", spec.TLSSecretName, err)
		}
		crt, key := string(sec.Data[corev1.TLSCertKey]), string(sec.Data[corev1.TLSPrivateKeyKey])
		if crt == "" || key == "" {
			return &specError{Reason: "InvalidSpec", Message: fmt.Sprintf(
				"Secret %s must have %s and %s keys for spec.ingress.tlsSecretName",
				spec.TLSSecretName, corev1.TLSCertKey, corev1.TLSPrivateKeyKey)}
		}
		tls["certificate"], tls["key"] = crt, key
		if ca := string(sec.Data["ca.crt"]); ca != "" {
			tls["caCertificate"] = ca
		}
	}
	return r.apply(ctx, of, route, func() error {
		route.SetLabels(objectLabels(of, "ingress"))
		route.SetAnnotations(spec.Annotations)
		return unstructured.SetNestedMap(route.Object, map[string]any{
			"host": spec.Host,
			"to":   map[string]any{"kind": "Service", "name": frontendName(of), "weight": int64(100)},
			"port": map[string]any{"targetPort": portNameHTTP},
			"tls":  tls,
		}, "spec")
	})
}
