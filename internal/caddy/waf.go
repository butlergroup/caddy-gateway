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

// NewWAF returns the OWASP Core Rule Set in blocking mode, loaded from the
// binary. No rule files have to be mounted into the data plane.
func NewWAF() *WAF {
	return &WAF{
		Handler:      "waf",
		LoadOWASPCRS: true,
		Directives: "Include @coraza.conf-recommended\n" +
			"Include @crs-setup.conf.example\n" +
			"Include @owasp_crs/*.conf\n" +
			"SecRuleEngine On",
	}
}
