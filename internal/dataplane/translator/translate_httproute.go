package translator

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Translate HTTPRoute - IngressRules Translation
// -----------------------------------------------------------------------------

// ingressRulesFromHTTPRoutes processes a list of HTTPRoute objects and translates
// then into Kong configuration objects.
func (t *Translator) ingressRulesFromHTTPRoutes() ingressRules {
	_ = "STUB: not implemented"
	return *new(ingressRules)
}

// Validate each HTTPRoute before translating and register translation failures if an HTTPRoute is invalid.

func validateHTTPRoute(httproute *gatewayapi.HTTPRoute, featureFlags FeatureFlags) error {
	_ = "STUB: not implemented"
	return nil

	// validation for HTTPRoutes will happen at a higher layer, but in spite of that we run
	// validation at this level as well as a fallback so that if routes are posted which
	// are invalid somehow make it past validation (e.g. the webhook is not enabled) we can
	// at least try to provide a helpful message about the situation in the manager logs.
}

// Kong supports query parameter match only with expression router,
// so we return error when query param match is specified and expression router is not enabled in the translator.

// ingressRulesFromHTTPRoutesWithCombinedService translates a list of HTTPRoutes to ingress rules.
// When the feature flag CombinedServicesFromDifferentHTTPRoutes is true, it combines rules with same backends
// to a single Kong gateway service across different HTTPRoutes in the same namespace.
// When the feature flag is false, it combines rules with same backends in an HTTPRoute to a Kong gateway service.
// When the feature flag ExpressionRoutes is set to true, expression based Kong routes will be translated from matches of HTTPRoutes.
// Otherwise, traditional Kong routes are translated.
func (t *Translator) ingressRulesFromHTTPRoutesWithCombinedService(httpRoutes []*gatewayapi.HTTPRoute, result *ingressRules) {
	_ = "STUB: not implemented"
	return
}

// For HTTPRoutes that errors happened in translation, register translation failures for them.

// Register HTTPRoute successfully translated if no translation error found.
