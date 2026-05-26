package translator

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Translate UDPRoute - IngressRules Translation
// -----------------------------------------------------------------------------

// ingressRulesFromUDPRoutes processes a list of UDPRoute objects and translates
// then into Kong configuration objects.
func (t *Translator) ingressRulesFromUDPRoutes() ingressRules {
	_ = "STUB: not implemented"
	return *new(ingressRules)
}

// at this point the object has been configured and can be
// reported as successfully translated.

// Translate generated Kong Route to expression based route.

func (t *Translator) ingressRulesFromUDPRoute(result *ingressRules, udproute *gatewayapi.UDPRoute) error {
	_ = "STUB: not implemented"
	return nil
}

// Each rule may represent a different set of backend services that will be accepting
// traffic, so we make separate routes and Kong services for every present rule.

// Determine the routes needed to route traffic to services for this rule.

// create a service and attach the routes to it

// cache the service to avoid duplicates in further loop iterations

// validateUDPRoute validates UDPRoute, and return a translation error if the spec is invalid.
// Validation for UDPRoutes will happen at a higher layer, but in spite of that we run
// validation at this level as well as a fallback so that if routes are posted which
// are invalid somehow make it past validation (e.g. the webhook is not enabled) we can
// at least try to provide a helpful message about the situation in the manager logs.
func validateUDPRoute(udproute *gatewayapi.UDPRoute) error { _ = "STUB: not implemented"; return nil }
