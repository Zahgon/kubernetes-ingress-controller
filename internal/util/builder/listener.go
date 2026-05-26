package builder

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// ListenerBuilder is a builder for gateway api Listener.
// Will set default values, as specified in the gateway API, for fields that are not set.
// Primarily used for testing.
type ListenerBuilder struct {
	listener gatewayapi.Listener
}

func NewListener(name string) *ListenerBuilder { _ = "STUB: not implemented"; return nil }

// Build returns the configured Listener.
func (b *ListenerBuilder) Build() gatewayapi.Listener {
	_ = "STUB: not implemented"

	// IntoSlice returns the configured Listener in a slice.
	return *new(gatewayapi.Listener)
}

func (b *ListenerBuilder) IntoSlice() []gatewayapi.Listener { _ = "STUB: not implemented"; return nil }

func (b *ListenerBuilder) WithPort(port int) *ListenerBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ListenerBuilder) HTTP() *ListenerBuilder { _ = "STUB: not implemented"; return nil }

func (b *ListenerBuilder) HTTPS() *ListenerBuilder { _ = "STUB: not implemented"; return nil }

func (b *ListenerBuilder) TLS() *ListenerBuilder { _ = "STUB: not implemented"; return nil }

func (b *ListenerBuilder) TCP() *ListenerBuilder { _ = "STUB: not implemented"; return nil }

func (b *ListenerBuilder) UDP() *ListenerBuilder { _ = "STUB: not implemented"; return nil }

func (b *ListenerBuilder) WithHostname(hostname string) *ListenerBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ListenerBuilder) WithAllowedRoutes(routes *gatewayapi.AllowedRoutes) *ListenerBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ListenerBuilder) WithTLSConfig(tlsConfig *gatewayapi.GatewayTLSConfig) *ListenerBuilder {
	_ = "STUB: not implemented"
	return nil
}
