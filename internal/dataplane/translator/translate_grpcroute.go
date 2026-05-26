package translator

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator/subtranslator"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Translate GRPCRoute - IngressRules Translation
// -----------------------------------------------------------------------------

// ingressRulesFromGRPCRoutes processes a list of GRPCRoute objects and translates
// then into Kong configuration objects.
func (t *Translator) ingressRulesFromGRPCRoutes() ingressRules {
	_ = "STUB: not implemented"
	return *new(ingressRules)
}

// at this point the object has been configured and can be
// reported as successfully translated.

func (t *Translator) ingressRulesFromGRPCRoute(result *ingressRules, grpcroute *gatewayapi.GRPCRoute) error {
	_ = "STUB: not implemented"
	// first we grab the spec and gather some metadata about the object
	return nil
}

// each rule may represent a different set of backend services that will be accepting
// traffic, so we make separate routes and Kong services for every present rule.

// Create a service and attach the routes to it.

// cache the service to avoid duplicates in further loop iterations

// ingressRulesFromGRPCRoutesUsingExpressionRoutes translates GRPCRoutes to expression based routes
// when ExpressionRoutes feature flag is enabled.
// Because we need to assign different priorities based on the hostname and match in the specification of GRPCRoutes,
// We need to split the GRPCRoutes into ones with only one hostname and one match, then assign priority to them
// and finally translate the split GRPCRoutes into Kong services and routes with assigned priorities.
func (t *Translator) ingressRulesFromGRPCRoutesUsingExpressionRoutes(grpcRoutes []*gatewayapi.GRPCRoute, result *ingressRules) {
	_ = "STUB: not implemented"
	// first, split GRPCRoutes by hostname and match.
	return
}

// record GRPCRoutes passing the validation and get translated.
// after they are translated, register the success event in the translator.

// assign priorities to split GRPCRoutes.

// generate Kong service and route from each split GRPC route with its assigned priority of Kong route.

// register successful translation of GRPCRoutes.

func (t *Translator) ingressRulesFromGRPCRouteWithPriority(
	rules *ingressRules,
	splitGRPCRouteMatchWithPriority subtranslator.SplitGRPCRouteMatchToPriority,
) {
	_ = "STUB: not implemented"
	return
}

// (very unlikely that) the rule index split from the source GRPCRoute is larger then length of original rules.

// Create a service and attach the routes to it.

// cache the service to avoid duplicates in further loop iterations

func grpcBackendRefsToBackendRefs(grpcBackendRef []gatewayapi.GRPCBackendRef) []gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return nil
}

// getProtocolForKongService returns the protocol for the Kong service configuration.
// In order to get the protocol, provided route's parentRefs are searched for a Gateway that has the matching listening ports.
func (t *Translator) getProtocolForKongService(grpcRoute *gatewayapi.GRPCRoute) string {
	_ = "STUB: not implemented"
	// When Gateway listens on HTTP use "grpc" protocol for the service. Otherwise for HTTPS use "grpcs".
	return ""
}

// getProtocolsForKongRoute returns Kong route protocols for a GRPCRoute based on attached Gateway listeners.
// When no listener can be resolved, we keep compatibility with previous behavior and allow both grpc and grpcs.
func (t *Translator) getProtocolsForKongRoute(grpcRoute *gatewayapi.GRPCRoute) []*string {
	_ = "STUB: not implemented"
	return nil
}
