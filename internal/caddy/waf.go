// SPDX-License-Identifier: Apache-2.0

package caddy

// The Coraza WAF is an external Caddy module (github.com/corazawaf/coraza-caddy/v2)
// registered as "http.handlers.waf". The gateway only serializes its config: the
// module itself lives in the data plane image, built with xcaddy, so nothing here
// has to import it.

type WAFHandlerName string

func (WAFHandlerName) MarshalJSON() ([]byte, error) {
	return []byte(`"waf"`), nil
}

// WAF is the Coraza module configuration.
type WAF struct {
	Handler WAFHandlerName `json:"handler"`

	// LoadOWASPCRS makes the OWASP Core Rule Set, compiled into the Caddy
	// binary by xcaddy, resolvable through the "@" prefixed paths.
	LoadOWASPCRS bool `json:"load_owasp_crs,omitempty"`

	// Directives is the inline SecLang configuration.
	Directives string `json:"directives,omitempty"`

	// TxIDReqHeader names the request header that carries the transaction ID,
	// set by a trusted upstream proxy.
	TxIDReqHeader string `json:"tx_id_req_header,omitempty"`
}

func (WAF) IAmAHandler() {}

// WAFOptions tunes the generated Coraza configuration.
type WAFOptions struct {
	// EngineMode is the ModSecurity engine mode: On, DetectionOnly or Off.
	// Empty means On.
	EngineMode string
	// ExtraDirectives is appended after the CRS, in the same SecLang config, so
	// it can add rules or override existing ones by id
	// (`SecRuleRemoveById 942100`).
	ExtraDirectives string
	// DisableCRS skips the OWASP Core Rule Set and keeps only the recommended
	// Coraza configuration plus ExtraDirectives.
	DisableCRS bool
}

// NewWAF returns the OWASP Core Rule Set in blocking mode, loaded from the
// binary. No rule files have to be mounted into the data plane.
func NewWAF() *WAF {
	return NewWAFWithOptions(WAFOptions{})
}

// NewWAFWithOptions returns the Coraza configuration described by opts.
func NewWAFWithOptions(opts WAFOptions) *WAF {
	mode := opts.EngineMode
	if mode == "" {
		mode = "On"
	}

	// The flow-control rules have to be declared before the CRS is loaded: they
	// run in phase 1 and keep the middleware out of long-lived connections,
	// which Coraza would otherwise buffer (an upgrade never reaches the client
	// and gRPC clients time out waiting for the trailer).
	directives := "SecRule REQUEST_HEADERS:Upgrade \"@rx (?i)websocket\" " +
		"\"id:9000001,phase:1,pass,nolog,ctl:ruleEngine=Off\"\n" +
		"SecRule REQUEST_HEADERS:Content-Type \"@rx ^application/grpc\" " +
		"\"id:9000002,phase:1,pass,nolog,ctl:ruleEngine=Off\"\n" +
		"Include @coraza.conf-recommended\n"

	if !opts.DisableCRS {
		directives += "Include @crs-setup.conf.example\n" +
			"Include @owasp_crs/*.conf\n"
	}

	if opts.ExtraDirectives != "" {
		directives += opts.ExtraDirectives + "\n"
	}

	directives += "SecRuleEngine " + mode

	return &WAF{
		Handler:      "waf",
		LoadOWASPCRS: !opts.DisableCRS,
		Directives:   directives,
	}
}
