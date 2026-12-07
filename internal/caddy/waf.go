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
		// The bypass rules have to be declared before the CRS is loaded: they
		// run in phase 1 and switch the engine off for the rest of the
		// transaction. Without them Coraza buffers the response, which breaks
		// every upgraded connection (the 101 never reaches the client) and
		// streaming gRPC (the client times out waiting for the trailer).
		Directives: "SecRule REQUEST_HEADERS:Upgrade \"@rx (?i)websocket\" " +
			"\"id:9000001,phase:1,pass,nolog,ctl:ruleEngine=Off\"\n" +
			"SecRule REQUEST_HEADERS:Content-Type \"@rx ^application/grpc\" " +
			"\"id:9000002,phase:1,pass,nolog,ctl:ruleEngine=Off\"\n" +
			"Include @coraza.conf-recommended\n" +
			"Include @crs-setup.conf.example\n" +
			"Include @owasp_crs/*.conf\n" +
			"SecRuleEngine On",
	}
}
