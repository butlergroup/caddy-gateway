// SPDX-License-Identifier: Apache-2.0

// Package v1alpha1 contains the API types owned by caddy-gateway.
// +kubebuilder:object:generate=true
// +groupName=caddyserver.com
package v1alpha1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	// GroupVersion is the group and version used to register these objects.
	GroupVersion = schema.GroupVersion{Group: "caddyserver.com", Version: "v1alpha1"}

	// SchemeBuilder collects the functions that add these types to a scheme.
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}

	// AddToScheme adds the types of this group to the given scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)
