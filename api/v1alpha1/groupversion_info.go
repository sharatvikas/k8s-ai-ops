// Package v1alpha1 contains API Schema definitions for the ai.k8s-ai-ops.io v1alpha1 API group
// +kubebuilder:object:generate=true
// +groupName=ai.k8s-ai-ops.io
package v1alpha1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	// GroupVersion is group version used to register these objects
	GroupVersion = schema.GroupVersion{Group: "ai.k8s-ai-ops.io", Version: "v1alpha1"}

	// SchemeBuilder is used to add functions to this group's scheme
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion} //nolint:staticcheck // kubebuilder scaffold; migrate when kubebuilder does

	// AddToScheme adds the types in this group-version to the given scheme
	AddToScheme = SchemeBuilder.AddToScheme
)
