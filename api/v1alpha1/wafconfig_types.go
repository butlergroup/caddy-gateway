// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// WAFEngineMode is the ModSecurity engine mode handed to Coraza.
// +kubebuilder:validation:Enum=On;DetectionOnly;Off
type WAFEngineMode string

const (
	// WAFEngineOn blocks the requests the rules match.
	WAFEngineOn WAFEngineMode = "On"
	// WAFEngineDetectionOnly only logs the matches.
	WAFEngineDetectionOnly WAFEngineMode = "DetectionOnly"
	// WAFEngineOff disables the rules but keeps the handler in the chain.
	WAFEngineOff WAFEngineMode = "Off"
)

// WAFConfigSpec configures the Coraza WAF applied to every HTTP route of the
// Gateways that select it through the GatewayClass parametersRef.
type WAFConfigSpec struct {
	// Enabled turns the WAF on. Kept as a pointer so that `enabled: false` is
	// distinguishable from the field being absent.
	// +kubebuilder:default=true
	Enabled *bool `json:"enabled,omitempty"`

	// EngineMode is the ModSecurity engine mode.
	// +kubebuilder:default=On
	EngineMode WAFEngineMode `json:"engineMode,omitempty"`

	// ExtraDirectives is appended after the OWASP Core Rule Set, in the same
	// SecLang config, so it can add rules or override existing ones by id
	// (for example: `SecRuleRemoveById 942100`).
	ExtraDirectives string `json:"extraDirectives,omitempty"`

	// DisableCRS loads only the recommended Coraza configuration and the
	// extra directives, without the OWASP Core Rule Set.
	DisableCRS bool `json:"disableCRS,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,shortName=wafc
// +kubebuilder:printcolumn:name="Enabled",type=boolean,JSONPath=`.spec.enabled`
// +kubebuilder:printcolumn:name="Engine",type=string,JSONPath=`.spec.engineMode`

// WAFConfig selects how the Coraza WAF runs on the data plane.
type WAFConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec WAFConfigSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true

// WAFConfigList contains a list of WAFConfig.
type WAFConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []WAFConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&WAFConfig{}, &WAFConfigList{})
}
