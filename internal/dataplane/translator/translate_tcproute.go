package translator

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Translate TCPRoute - IngressRules Translation
// -----------------------------------------------------------------------------

// ingressRulesFromTCPRoutes processes a list of TCPRoute objects and translates
// then into Kong configuration objects.
func (t *Translator) ingressRulesFromTCPRoutes() ingressRules {
	_ = "STUB: not implemented"
	return *new(ingressRules)
}

// at this point the object has been configured and can be
// reported as successfully translated.

func (t *Translator) ingressRulesFromTCPRoute(result *ingressRules, tcproute *gatewayapi.TCPRoute) error {
	_ = "STUB: not implemented"
	return nil
}

// Each rule may represent a different set of backend services that will be accepting
// traffic, so we make separate routes and Kong services for every present rule.

// Determine the routes needed to route traffic to services for this rule.

// create a service and attach the routes to it

// cache the service to avoid duplicates in further loop iterations
