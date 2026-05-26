package translator

import (
	"github.com/kong/go-kong/kong"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Translate Gateway Routes - Utils
// -----------------------------------------------------------------------------

type tTCPorUDPorTLSRoute interface {
	// Only accept TCP, UDP and TLS routes
	*gatewayapi.UDPRoute | *gatewayapi.TCPRoute | *gatewayapi.TLSRoute
}

type tRoute interface {
	tTCPorUDPorTLSRoute
	// Route fulfills client.Object interface (necessary for e.g. GetObjectKind()).
	client.Object
}

type tRouteRule interface {
	gatewayapi.UDPRouteRule | gatewayapi.TCPRouteRule | gatewayapi.TLSRouteRule
}

// checkBackendRefs checks if BackendRefs are properly configured for
// TCPRouteRule, UDPRouteRule or TLSRouteRule.
func checkBackendRefs[TRouteRule tRouteRule](t TRouteRule) error {
	_ = "STUB: not implemented"
	// This is necessary because as of go1.18 (and go1.19) one cannot use common
	// struct fields in generic code.
	//
	// Related golang issue: https://github.com/golang/go/issues/48522
	return nil
}

// TLSRoutes don't require BackendRefs.

// generateKongRoutesFromRouteRule converts a Gateway Route (TCP, UDP or TLS) rule
// to one or more Kong Route objects to route traffic to services.
func generateKongRoutesFromRouteRule[T tRoute, TRule tRouteRule](
	route T,
	gwPorts []gatewayapi.PortNumber,
	ruleNumber int,
	rule TRule,
) ([]kongstate.Route, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// routeToKongRoute converts Gateway Route to kong.Route.
func routeToKongRoute[TRoute tTCPorUDPorTLSRoute](
	r TRoute,
	gwPorts []gatewayapi.PortNumber,
	ruleNumber int,
) kong.Route {
	_ = "STUB: not implemented"
	return *new(kong.Route)
}

func udpRouteToKongRoute(
	r *gatewayapi.UDPRoute,
	destinations []*kong.CIDRPort,
	ruleNumber int,
) kong.Route {
	_ = "STUB: not implemented"
	return *new(kong.Route)
}

func tcpRouteToKongRoute(
	r *gatewayapi.TCPRoute,
	destinations []*kong.CIDRPort,
	ruleNumber int,
) kong.Route {
	_ = "STUB: not implemented"
	return *new(kong.Route)
}

func tlsRouteToKongRoute(r *gatewayapi.TLSRoute, ruleNumber int) kong.Route {
	_ = "STUB: not implemented"
	return *new(kong.Route)
}

type routeType string

const (
	tlsRouteType routeType = "tlsroute"
	tcpRouteType routeType = "tcproute"
	udpRouteType routeType = "udproute"
)

// generateRouteName returns a route name for kong.Route given the provided params.
func generateRouteName(typ routeType, namespace, name string, ruleNumber int) string {
	_ = "STUB: not implemented"
	return ""
}

func (t *Translator) getGatewayListeningPorts(
	routeNamespace string,
	protocol gatewayapi.ProtocolType,
	prs []gatewayapi.ParentReference,
) []gatewayapi.PortNumber {
	_ = "STUB: not implemented"
	return nil
}

// When namespace is explicitly specified in the parentRef,
// it should be used instead of namespace of the whole Route.

// Skip when attached Gateway is not found.

// Get explicitly referenced Gateway listening ports by ParentReference configuration.
// If no sectionName is specified, all ports are used (according to the specification
// "When unspecified (empty string), this will reference the entire resource." - see
// https://github.com/kubernetes-sigs/gateway-api/blob/ebe9f31ef27819c3b29f698a3e9b91d279453c59/apis/v1/shared_types.go#L107).
