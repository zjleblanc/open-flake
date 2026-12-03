package controller

import (
	"context"

	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

var routeGVK = schema.GroupVersionKind{Group: "route.openshift.io", Version: "v1", Kind: "Route"}

// reconcileIngress exposes the frontend. It creates a Route when the cluster
// serves route.openshift.io, otherwise an Ingress (ADR 0007).
func (r *OpenFlakeReconciler) reconcileIngress(ctx context.Context, of *v1alpha1.OpenFlake) error {
	if of.Spec.Ingress == nil {
		return nil
	}
	if r.RouteAvailable {
		return r.reconcileRoute(ctx, of)
	}
	return r.reconcileK8sIngress(ctx, of)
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
	return r.apply(ctx, of, route, func() error {
		route.SetLabels(objectLabels(of, "ingress"))
		route.SetAnnotations(spec.Annotations)
		return unstructured.SetNestedMap(route.Object, map[string]any{
			"host": spec.Host,
			"to":   map[string]any{"kind": "Service", "name": frontendName(of), "weight": int64(100)},
			"port": map[string]any{"targetPort": portNameHTTP},
			"tls": map[string]any{
				"termination":                   "edge",
				"insecureEdgeTerminationPolicy": "Redirect",
			},
		}, "spec")
	})
}
