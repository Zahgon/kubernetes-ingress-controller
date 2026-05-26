package translator

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Translate TLSRoute - IngressRules Translation
// -----------------------------------------------------------------------------

// ingressRulesFromTLSRoutes processes a list of TLSRoute objects and translates
// then into Kong configuration objects.
func (t *Translator) ingressRulesFromTLSRoutes() ingressRules {
	_ = "STUB: not implemented"
	return *new(ingressRules)
}

// at this point the object has been configured and can be
// reported as successfully translated.

func (t *Translator) ingressRulesFromTLSRoute(result *ingressRules, tlsroute *gatewayapi.TLSRoute) error {
	_ = "STUB: not implemented"
	return nil
}

// Each rule may represent a different set of backend services that will be accepting
// traffic, so we make separate routes and Kong services for every present rule.

// Determine the routes needed to route traffic to services for this rule.
// TLSRoute matches based on hostname with Gateway listener thus passing gwPorts is pointless.

// Change protocols in route to tls_passthrough.

// create a service and attach the routes to it

// cache the service to avoid duplicates in further loop iterations

// isTLSRoutePassthrough returns true if we need to configure TLS passthrough to kong
// for the tlsroute object.
// returns a non-nil error if we failed to get the supported gateway.
func (t *Translator) isTLSRoutePassthrough(tlsroute *gatewayapi.TLSRoute) (bool, error) {
	_ = "STUB: not implemented"
	// reconcile loop will push TLSRoute object with updated status when
	// gateway is ready and TLSRoute object becomes stable.
	// so we get the supported gateways from status.parents.
	return false, nil
}

// log an error if the gateway expected to support the TLSRoute is not found in our cache.

// If any of the gateway's listeners is configured to passthrough
// TLS requests, we return true.
