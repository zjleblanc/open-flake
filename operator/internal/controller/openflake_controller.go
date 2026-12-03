/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/discovery"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	v1alpha1 "github.com/zjleblanc/open-flake/operator/api/v1alpha1"
)

// Condition types reported on OpenFlake.status.conditions.
const (
	CondAvailable     = "Available"
	CondReconciled    = "Reconciled"
	CondDatabaseReady = "DatabaseReady"
	CondBackendReady  = "BackendReady"
	CondFrontendReady = "FrontendReady"
)

// OpenFlakeReconciler reconciles a OpenFlake object
type OpenFlakeReconciler struct {
	client.Client
	Scheme *runtime.Scheme

	// RouteAvailable is true when the cluster serves route.openshift.io/v1
	// (ADR 0007). Detected once at startup.
	RouteAvailable bool

	// ClusterDomain is the cluster's DNS domain (default "cluster.local"). The
	// frontend needs a fully qualified backend name (ADR 0009).
	ClusterDomain string
}

func (r *OpenFlakeReconciler) clusterDomain() string {
	if r.ClusterDomain != "" {
		return r.ClusterDomain
	}
	return "cluster.local"
}

// +kubebuilder:rbac:groups=openflake.io,resources=openflakes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=openflake.io,resources=openflakes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=openflake.io,resources=openflakes/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments;statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services;secrets;persistentvolumeclaims,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=route.openshift.io,resources=routes;routes/custom-host,verbs=get;list;watch;create;update;patch;delete

// Reconcile drives the cluster toward the state described by an OpenFlake.
func (r *OpenFlakeReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	of := &v1alpha1.OpenFlake{}
	if err := r.Get(ctx, req.NamespacedName, of); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if !of.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}
	orig := of.DeepCopy()

	if err := validate(of); err != nil {
		log.Info("invalid spec", "reason", err.Error())
		setCond(of, CondReconciled, metav1.ConditionFalse, "InvalidSpec", err.Error())
		setCond(of, CondAvailable, metav1.ConditionFalse, "InvalidSpec", "spec is invalid")
		// A spec edit triggers a new reconcile; retrying would not help.
		return ctrl.Result{}, r.patchStatus(ctx, of, orig)
	}

	steps := []struct {
		name string
		fn   func(context.Context, *v1alpha1.OpenFlake) error
	}{
		{"credentials", r.reconcileCredentials},
		{volAttachments, r.reconcileAttachments},
		{portNamePostgres, r.reconcilePostgres},
		{"backend", r.reconcileBackend},
		{"frontend", r.reconcileFrontend},
		{"ingress", r.reconcileIngress},
	}
	for _, s := range steps {
		if err := s.fn(ctx, of); err != nil {
			// A conflict means another writer (often our own previous update) changed
			// the object first. It is routine optimistic concurrency, not a failure:
			// retry without flipping the Reconciled condition.
			if apierrors.IsConflict(err) {
				log.V(1).Info("conflict, requeueing", "step", s.name)
				return ctrl.Result{RequeueAfter: time.Second}, nil
			}
			setCond(of, CondReconciled, metav1.ConditionFalse, "ReconcileError",
				fmt.Sprintf("%s: %v", s.name, err))
			if perr := r.patchStatus(ctx, of, orig); perr != nil {
				log.Error(perr, "failed to patch status")
			}
			return ctrl.Result{}, fmt.Errorf("reconcile %s: %w", s.name, err)
		}
	}
	setCond(of, CondReconciled, metav1.ConditionTrue, "Reconciled", "all resources are up to date")

	if err := r.computeReadiness(ctx, of); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.patchStatus(ctx, of, orig)
}

// validate rejects specs the operator cannot safely realise.
func validate(of *v1alpha1.OpenFlake) error {
	be := of.Spec.Backend
	if be.Replicas != nil && *be.Replicas > 1 &&
		of.Spec.Attachments.ExistingClaim == "" &&
		attachmentsAccessMode(of) == corev1.ReadWriteOnce {
		return fmt.Errorf("spec.backend.replicas=%d needs shared attachment storage: "+
			"set spec.attachments.accessMode=ReadWriteMany or spec.attachments.existingClaim", *be.Replicas)
	}
	return nil
}

func (r *OpenFlakeReconciler) computeReadiness(ctx context.Context, of *v1alpha1.OpenFlake) error {
	ns := of.Namespace

	sts := &appsv1.StatefulSet{}
	dbReady, err := r.fetchReady(ctx, postgresName(of), ns, sts, func() bool { return sts.Status.ReadyReplicas >= 1 })
	if err != nil {
		return err
	}
	be := &appsv1.Deployment{}
	beReady, err := r.fetchReady(ctx, backendName(of), ns, be, func() bool { return deploymentReady(be) })
	if err != nil {
		return err
	}
	fe := &appsv1.Deployment{}
	feReady, err := r.fetchReady(ctx, frontendName(of), ns, fe, func() bool { return deploymentReady(fe) })
	if err != nil {
		return err
	}

	setReady(of, CondDatabaseReady, dbReady)
	setReady(of, CondBackendReady, beReady)
	setReady(of, CondFrontendReady, feReady)
	if dbReady && beReady && feReady {
		setCond(of, CondAvailable, metav1.ConditionTrue, "AllReady", "database, backend and frontend are ready")
		of.Status.ObservedVersion = of.Spec.Version
	} else {
		setCond(of, CondAvailable, metav1.ConditionFalse, "NotReady", "waiting for components to become ready")
	}
	of.Status.URL = r.publicURL(of)
	return nil
}

func (r *OpenFlakeReconciler) fetchReady(
	ctx context.Context, name, ns string, obj client.Object, ready func() bool,
) (bool, error) {
	if err := r.Get(ctx, client.ObjectKey{Name: name, Namespace: ns}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return ready(), nil
}

// deploymentReady is true once the latest generation is fully rolled out.
func deploymentReady(d *appsv1.Deployment) bool {
	want := int32(1)
	if d.Spec.Replicas != nil {
		want = *d.Spec.Replicas
	}
	return d.Status.ObservedGeneration >= d.Generation &&
		d.Status.UpdatedReplicas >= want &&
		d.Status.AvailableReplicas >= want
}

func setReady(of *v1alpha1.OpenFlake, condType string, ready bool) {
	if ready {
		setCond(of, condType, metav1.ConditionTrue, "Ready", "")
		return
	}
	setCond(of, condType, metav1.ConditionFalse, "NotReady", "")
}

func setCond(of *v1alpha1.OpenFlake, t string, s metav1.ConditionStatus, reason, msg string) {
	meta.SetStatusCondition(&of.Status.Conditions, metav1.Condition{
		Type: t, Status: s, Reason: reason, Message: msg, ObservedGeneration: of.Generation,
	})
}

func (r *OpenFlakeReconciler) patchStatus(ctx context.Context, of, orig *v1alpha1.OpenFlake) error {
	return r.Status().Patch(ctx, of, client.MergeFrom(orig))
}

// DetectRoute reports whether the cluster serves route.openshift.io/v1.
func DetectRoute(dc discovery.DiscoveryInterface) bool {
	_, err := dc.ServerResourcesForGroupVersion("route.openshift.io/v1")
	return err == nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *OpenFlakeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.OpenFlake{}).
		Owns(&appsv1.Deployment{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Owns(&corev1.Secret{}).
		Owns(&networkingv1.Ingress{}).
		Named("openflake").
		Complete(r)
}
