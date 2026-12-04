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
	"errors"
	"fmt"
	"slices"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/discovery"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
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
	// CondDatabaseStorage is False when spec.database storage no longer matches
	// the StatefulSet's write-once volume claim template.
	CondDatabaseStorage = "DatabaseStorageSynced"
	// CondAttachmentsStorage is the same for the operator-created attachments PVC.
	CondAttachmentsStorage = "AttachmentsStorageSynced"
)

// Reasons set on the Reconciled condition.
const (
	reasonInvalidSpec = "InvalidSpec"
	reasonImmutable   = "Immutable"
	reasonInSync      = "InSync"
)

// specError is a problem the user must fix: retrying does not help. It is
// reported on the Reconciled and Available conditions instead of failing the
// reconcile. RequeueAfter covers causes no watch observes.
type specError struct {
	Reason       string
	Message      string
	RequeueAfter time.Duration
}

func (e *specError) Error() string { return e.Message }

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
// +kubebuilder:rbac:groups="",resources=services;persistentvolumeclaims,verbs=get;list;watch;create;update;patch;delete
// Secrets are read by name and never listed or watched, so the operator cannot
// enumerate Secrets (see the manager Client's cache settings in cmd/main.go).
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;create;update;patch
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

	if err := r.validate(of); err != nil {
		return r.reportSpecError(ctx, of, orig, &specError{Reason: reasonInvalidSpec, Message: err.Error()})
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
			if se, ok := errors.AsType[*specError](err); ok {
				return r.reportSpecError(ctx, of, orig, se)
			}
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

// reportSpecError records a user-fixable problem. A spec edit triggers a new
// reconcile, so only causes outside the watches request a requeue.
func (r *OpenFlakeReconciler) reportSpecError(
	ctx context.Context, of, orig *v1alpha1.OpenFlake, se *specError,
) (ctrl.Result, error) {
	logf.FromContext(ctx).Info("Reconcile stopped", "reason", se.Reason, "message", se.Message)
	setCond(of, CondReconciled, metav1.ConditionFalse, se.Reason, se.Message)
	setCond(of, CondAvailable, metav1.ConditionFalse, se.Reason, "reconciliation is stopped, see the Reconciled condition")
	return ctrl.Result{RequeueAfter: se.RequeueAfter}, r.patchStatus(ctx, of, orig)
}

// validate rejects specs the operator cannot safely realise.
func (r *OpenFlakeReconciler) validate(of *v1alpha1.OpenFlake) error {
	if of.Spec.Database.Flavor == v1alpha1.DatabaseFlavorUpstream && r.openShift() {
		return fmt.Errorf("spec.database.flavor=Upstream cannot run on OpenShift: the upstream image " +
			"needs a fixed UID but restricted-v2 assigns an arbitrary one; use SCLorg")
	}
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

	r.setDatabaseStorageCondition(of, sts)
	if err := r.setAttachmentsStorageCondition(ctx, of); err != nil {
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
	of.Status.URL = r.publicURL(of) // "" clears a published URL: the field is not omitempty
	return nil
}

// setDatabaseStorageCondition reports when spec.database.storageSize or
// storageClassName differ from the live StatefulSet claim template. The
// template is write-once, so such an edit would otherwise look applied.
func (r *OpenFlakeReconciler) setDatabaseStorageCondition(of *v1alpha1.OpenFlake, sts *appsv1.StatefulSet) {
	if len(sts.Spec.VolumeClaimTemplates) == 0 {
		return
	}
	live := sts.Spec.VolumeClaimTemplates[0].Spec
	db := of.Spec.Database
	want := quantityOrDefault(db.StorageSize)
	got := live.Resources.Requests[corev1.ResourceStorage]
	wantClass, gotClass := ptr.Deref(db.StorageClassName, ""), ptr.Deref(live.StorageClassName, "")
	if want.Cmp(got) == 0 && wantClass == gotClass {
		setCond(of, CondDatabaseStorage, metav1.ConditionTrue, reasonInSync, "")
		return
	}
	setCond(of, CondDatabaseStorage, metav1.ConditionFalse, reasonImmutable, fmt.Sprintf(
		"the database volume claim is fixed at creation (size %s, class %q); the spec asks for size %s, class %q. "+
			"Resize the PVC data-%s-0 directly if the StorageClass allows it",
		got.String(), gotClass, want.String(), wantClass, postgresName(of)))
}

// setAttachmentsStorageCondition is setDatabaseStorageCondition for the
// operator-created attachments PVC, whose spec is also write-once. The
// StorageClass is compared only when set: the API server fills in the default
// class on a PVC that names none.
func (r *OpenFlakeReconciler) setAttachmentsStorageCondition(ctx context.Context, of *v1alpha1.OpenFlake) error {
	if of.Spec.Attachments.ExistingClaim != "" {
		meta.RemoveStatusCondition(&of.Status.Conditions, CondAttachmentsStorage)
		return nil
	}
	pvc := &corev1.PersistentVolumeClaim{}
	if err := r.Get(ctx, client.ObjectKey{Name: attachmentsName(of), Namespace: of.Namespace}, pvc); err != nil {
		return client.IgnoreNotFound(err)
	}
	a := of.Spec.Attachments
	want := quantityOrDefault(a.StorageSize)
	got := pvc.Spec.Resources.Requests[corev1.ResourceStorage]
	classOK := a.StorageClassName == nil || ptr.Deref(pvc.Spec.StorageClassName, "") == *a.StorageClassName
	modeOK := slices.Contains(pvc.Spec.AccessModes, attachmentsAccessMode(of))
	if want.Cmp(got) == 0 && classOK && modeOK {
		setCond(of, CondAttachmentsStorage, metav1.ConditionTrue, reasonInSync, "")
		return nil
	}
	setCond(of, CondAttachmentsStorage, metav1.ConditionFalse, reasonImmutable, fmt.Sprintf(
		"the attachments PVC %s is fixed at creation (size %s, access modes %v); the spec asks for a different "+
			"size, class or access mode. Resize the PVC directly if the StorageClass allows it, or recreate it",
		pvc.Name, got.String(), pvc.Spec.AccessModes))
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
	// A deliberately stopped component is not an available one.
	return want > 0 &&
		d.Status.ObservedGeneration >= d.Generation &&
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

// DetectRoute reports whether the cluster serves route.openshift.io/v1. Only a
// definite "not found" means no: any other error (an API server blip at
// startup) is returned, because guessing "no" would silently switch the whole
// operator to Ingress mode and the Upstream database default.
func DetectRoute(dc discovery.DiscoveryInterface) (bool, error) {
	_, err := dc.ServerResourcesForGroupVersion("route.openshift.io/v1")
	if err == nil {
		return true, nil
	}
	if apierrors.IsNotFound(err) {
		return false, nil
	}
	return false, err
}

// SetupWithManager sets up the controller with the Manager.
func (r *OpenFlakeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	b := ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.OpenFlake{}).
		Owns(&appsv1.Deployment{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Owns(&networkingv1.Ingress{})
	if r.RouteAvailable {
		// Registered only when the API group exists: on plain Kubernetes the
		// watch would fail manager startup.
		route := &unstructured.Unstructured{}
		route.SetGroupVersionKind(routeGVK)
		b = b.Watches(route, handler.EnqueueRequestForOwner(
			mgr.GetScheme(), mgr.GetRESTMapper(), &v1alpha1.OpenFlake{}, handler.OnlyControllerOwner()))
	}
	return b.Named("openflake").Complete(r)
}
