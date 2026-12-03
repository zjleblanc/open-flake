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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// OpenFlakeSpec defines the desired state of OpenFlake.
//
// Per ADR 0004 the spec is intentionally thin: only settings the operator must
// reason about are typed. Any other backend setting is passed through env/envFrom.
type OpenFlakeSpec struct {
	// version is the OpenFlake release tag (e.g. "v1.2.3") used for both the
	// backend and frontend images unless overridden per component.
	// +kubebuilder:validation:MinLength=1
	// +required
	Version string `json:"version"`

	// imageRegistry is the registry/namespace holding the openflake-backend and
	// openflake-frontend images.
	// +kubebuilder:default="quay.io/zleblanc"
	// +optional
	ImageRegistry string `json:"imageRegistry,omitempty"`

	// imagePullSecrets are referenced by every pod the operator creates.
	// +optional
	ImagePullSecrets []corev1.LocalObjectReference `json:"imagePullSecrets,omitempty"`

	// secretKeySecretRef references a Secret key holding the backend SECRET_KEY
	// (token signing). When unset a random value is generated into
	// <name>-credentials on first reconcile and never rotated. Changing it
	// invalidates issued tokens.
	// +optional
	SecretKeySecretRef *corev1.SecretKeySelector `json:"secretKeySecretRef,omitempty"`

	// backend configures the FastAPI backend.
	// +optional
	Backend BackendSpec `json:"backend,omitzero"`

	// frontend configures the nginx frontend.
	// +optional
	Frontend FrontendSpec `json:"frontend,omitzero"`

	// database configures the operator-managed PostgreSQL (ADR 0006).
	// +optional
	Database DatabaseSpec `json:"database,omitzero"`

	// attachments configures attachment storage.
	// +optional
	Attachments AttachmentsSpec `json:"attachments,omitzero"`

	// admin configures the initial admin account.
	// +optional
	Admin AdminSpec `json:"admin,omitzero"`

	// ingress exposes the frontend outside the cluster. When unset, only a
	// ClusterIP Service is created.
	// +optional
	Ingress *IngressSpec `json:"ingress,omitempty"`
}

// ComponentSpec holds settings common to the backend and frontend.
type ComponentSpec struct {
	// image overrides the computed image (registry/name:version). Digests allowed.
	// +optional
	Image string `json:"image,omitempty"`

	// replicas is the desired pod count.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=0
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// resources are the container resource requests/limits.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitzero"`
}

// BackendSpec configures the backend.
type BackendSpec struct {
	ComponentSpec `json:",inline"`

	// env is passed verbatim to the backend container and overrides any
	// operator-derived value of the same name (BASE_URL, CORS_ORIGINS, ...).
	// +optional
	Env []corev1.EnvVar `json:"env,omitempty"`

	// envFrom is passed verbatim to the backend container.
	// +optional
	EnvFrom []corev1.EnvFromSource `json:"envFrom,omitempty"`

	// classHierarchyConfigMaps are ConfigMaps whose *.json keys are mounted as
	// extra CMDB hierarchy exports (CMDB_HIERARCHY_EXTRA_DIR).
	// +optional
	ClassHierarchyConfigMaps []string `json:"classHierarchyConfigMaps,omitempty"`
}

// FrontendSpec configures the frontend.
type FrontendSpec struct {
	ComponentSpec `json:",inline"`
}

// DatabaseFlavor selects which PostgreSQL container image contract is used.
// +kubebuilder:validation:Enum=Upstream;SCLorg
type DatabaseFlavor string

const (
	// DatabaseFlavorUpstream is the Docker Hub "postgres" image (POSTGRES_* env,
	// data in /var/lib/postgresql/data). Needs a fixed UID, so it is the default
	// on Kubernetes but not on OpenShift.
	DatabaseFlavorUpstream DatabaseFlavor = "Upstream"
	// DatabaseFlavorSCLorg is the sclorg/Red Hat PostgreSQL image (POSTGRESQL_*
	// env, data in /var/lib/pgsql/data). Runs as any UID in group 0, so it is the
	// default on OpenShift.
	DatabaseFlavorSCLorg DatabaseFlavor = "SCLorg"
)

// DatabaseSpec configures the managed PostgreSQL StatefulSet.
type DatabaseSpec struct {
	// flavor selects the image contract: Upstream (postgres:16-alpine) or SCLorg
	// (quay.io/sclorg/postgresql-16-c9s). Defaults to SCLorg on OpenShift and
	// Upstream elsewhere. Set it when overriding image with the other kind.
	// +optional
	Flavor DatabaseFlavor `json:"flavor,omitempty"`

	// image overrides the PostgreSQL image. Defaults to the image for the flavor.
	// A custom image must follow the flavor's environment and data-path contract.
	// +optional
	Image string `json:"image,omitempty"`

	// passwordSecretRef references a Secret key holding the database password.
	// When unset a random value is generated into <name>-credentials on first
	// reconcile and never rotated. The password is only applied when the database
	// is first initialised: changing it afterwards does not change the existing
	// database user.
	// +optional
	PasswordSecretRef *corev1.SecretKeySelector `json:"passwordSecretRef,omitempty"`

	// storageSize is the PVC size.
	// +kubebuilder:default="5Gi"
	// +optional
	StorageSize resource.Quantity `json:"storageSize,omitzero"`

	// storageClassName selects the StorageClass; empty uses the cluster default.
	// +optional
	StorageClassName *string `json:"storageClassName,omitempty"`

	// resources are the container resource requests/limits.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitzero"`
}

// AttachmentsSpec configures attachment storage.
type AttachmentsSpec struct {
	// existingClaim uses a pre-created PVC instead of creating one.
	// +optional
	ExistingClaim string `json:"existingClaim,omitempty"`

	// storageSize is the size of the operator-created PVC.
	// +kubebuilder:default="5Gi"
	// +optional
	StorageSize resource.Quantity `json:"storageSize,omitzero"`

	// storageClassName selects the StorageClass; empty uses the cluster default.
	// +optional
	StorageClassName *string `json:"storageClassName,omitempty"`

	// accessMode of the operator-created PVC. Use ReadWriteMany with more
	// than one backend replica.
	// +kubebuilder:default=ReadWriteOnce
	// +optional
	AccessMode corev1.PersistentVolumeAccessMode `json:"accessMode,omitempty"`
}

// AdminSpec configures the initial admin account.
type AdminSpec struct {
	// username of the initial admin.
	// +kubebuilder:default="admin"
	// +optional
	Username string `json:"username,omitempty"`

	// passwordSecretRef references a Secret key holding the admin password.
	// When unset a random password is generated into <name>-credentials.
	// +optional
	PasswordSecretRef *corev1.SecretKeySelector `json:"passwordSecretRef,omitempty"`
}

// IngressSpec exposes the frontend. On clusters serving route.openshift.io a
// Route is created instead of an Ingress (ADR 0007).
type IngressSpec struct {
	// host is the public hostname.
	// +kubebuilder:validation:MinLength=1
	// +required
	Host string `json:"host"`

	// className is the IngressClass (ignored for Routes).
	// +optional
	ClassName *string `json:"className,omitempty"`

	// annotations are added to the Ingress/Route (e.g. cert-manager.io/cluster-issuer).
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`

	// tlsSecretName enables TLS using this kubernetes.io/tls Secret; empty serves
	// plain HTTP unless the platform or an annotation provisions certificates.
	// On a Route the Secret's certificate, key and optional ca.crt are copied
	// into the Route (edge termination); the Secret must exist.
	// +optional
	TLSSecretName string `json:"tlsSecretName,omitempty"`
}

// OpenFlakeStatus defines the observed state of OpenFlake.
type OpenFlakeStatus struct {
	// observedVersion is the version last fully rolled out.
	// +optional
	ObservedVersion string `json:"observedVersion,omitempty"`

	// url is the externally reachable address, when ingress is configured.
	// Empty when it is not. Deliberately not omitempty: the status merge patch
	// must be able to clear a previously published URL.
	// +optional
	URL string `json:"url"`

	// conditions: Available, DatabaseReady, BackendReady, FrontendReady.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.spec.version`
// +kubebuilder:printcolumn:name="Available",type=string,JSONPath=`.status.conditions[?(@.type=="Available")].status`
// +kubebuilder:printcolumn:name="URL",type=string,JSONPath=`.status.url`

// OpenFlake is the Schema for the openflakes API
type OpenFlake struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of OpenFlake
	// +required
	Spec OpenFlakeSpec `json:"spec"`

	// status defines the observed state of OpenFlake
	// +optional
	Status OpenFlakeStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// OpenFlakeList contains a list of OpenFlake
type OpenFlakeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []OpenFlake `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &OpenFlake{}, &OpenFlakeList{})
		return nil
	})
}
