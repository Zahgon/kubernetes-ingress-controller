package builder

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// RouteGroupKindBuilder is a builder for gateway api RouteGroupKind.
// Will set default values, as specified in the gateway API, for fields that are not set.
// Primarily used for testing.
type RouteGroupKindBuilder struct {
	routeGroupKind gatewayapi.RouteGroupKind
}

func NewRouteGroupKind() *RouteGroupKindBuilder { _ = "STUB: not implemented"; return nil }

// Build returns the configured RouteGroupKind.
func (b *RouteGroupKindBuilder) Build() gatewayapi.RouteGroupKind {
	_ = "STUB: not implemented"
	return *

	// IntoSlice returns the configured RouteGroupKind in a slice.
	new(gatewayapi.RouteGroupKind)
}

func (b *RouteGroupKindBuilder) IntoSlice() []gatewayapi.RouteGroupKind {
	_ = "STUB: not implemented"
	return nil
}

func (b *RouteGroupKindBuilder) TCPRoute() *RouteGroupKindBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *RouteGroupKindBuilder) HTTPRoute() *RouteGroupKindBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *RouteGroupKindBuilder) UDPRoute() *RouteGroupKindBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *RouteGroupKindBuilder) TLSRoute() *RouteGroupKindBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *RouteGroupKindBuilder) GRPCRoute() *RouteGroupKindBuilder {
	_ = "STUB: not implemented"
	return nil
}
