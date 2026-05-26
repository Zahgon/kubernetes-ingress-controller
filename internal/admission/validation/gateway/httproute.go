package gateway

import (
	"context"

	"github.com/kong/go-kong/kong"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

type routeValidator interface {
	Validate(context.Context, *kong.Route) (bool, string, error)
}

// -----------------------------------------------------------------------------
// Validation - HTTPRoute - Public Functions
// -----------------------------------------------------------------------------

// ValidateHTTPRoute provides a suite of validation for a given HTTPRoute and
// any number of Gateway resources it's attached to that the caller wants to
// have it validated against. It checks supported features, linked objects,
// and uses provided routesValidator to validate the route against Kong Gateway
// validation endpoint.
func ValidateHTTPRoute(
	ctx context.Context,
	routesValidator routeValidator,
	translatorFeatures translator.FeatureFlags,
	httproute *gatewayapi.HTTPRoute,
	managerClient client.Client,
) (bool, string, error) {
	_ = "STUB: not implemented"
	// Check if route is managed by this controller. If not, we don't need to validate it.
	return false, "", nil
}

// Validate that no unsupported features are in use.

// Validate that the route uses only supported annotations.

// Validate that the route is valid against Kong Gateway.

// -----------------------------------------------------------------------------
// Validation - HTTPRoute - Private Functions
// -----------------------------------------------------------------------------

// parentRefIsGateway returns true if the group/kind of ParentReference is empty or gateway.networking.k8s.io/Gateway.
func parentRefIsGateway(parentRef gatewayapi.ParentReference) bool {
	_ = "STUB: not implemented"
	return false
}

// ensureHTTPRouteIsManagedByController checks whether the provided HTTPRoute is managed by this controller implementation.
func ensureHTTPRouteIsManagedByController(ctx context.Context, httproute *gatewayapi.HTTPRoute, managerClient client.Client) (bool, error) {
	_ = "STUB: not implemented"
	// In order to be sure whether an HTTPRoute resource is managed by this
	// controller we ignore references to Gateway resources that do not exist.
	return false, nil
}

// Skip the parentRefs that are not Gateways because they cannot refer to the controller.
// https://github.com/Kong/kubernetes-ingress-controller/issues/5912

// Determine the namespace of the gateway referenced via parentRef. If no
// explicit namespace is provided, assume the namespace of the route.

// gather the Gateway resource referenced by parentRef and fail validation
// if there is no such Gateway resource.

// Pull the referenced GatewayClass object from the Gateway.

// Determine ultimately whether the Gateway is managed by this controller implementation.

// If we get here, the HTTPRoute is not managed by this controller.

// validateHTTPRouteFeatures checks for features that are not supported by this
// HTTPRoute implementation and validates that the provided object is not using
// any of those unsupported features.
func validateHTTPRouteFeatures(httproute *gatewayapi.HTTPRoute, translatorFeatures translator.FeatureFlags) error {
	_ = "STUB: not implemented"
	// list of filters currently supported.
	return nil
}

// Filters not listed in supportedFilterMap are not supported.

// Specifying filters in backendRef is not supported.

// We don't support any backendRef types except Kubernetes Services.

// We support query parameters matching rules only with expression router.

// -----------------------------------------------------------------------------
// Validation - HTTPRoute - Private Utility Functions
// -----------------------------------------------------------------------------

func validateWithKongGateway(
	ctx context.Context, routesValidator routeValidator, translatorFeatures translator.FeatureFlags, httproute *gatewayapi.HTTPRoute,
) (bool, string) {
	_ = "STUB: not implemented"
	// Translate HTTPRoute to Kong Route object(s) that can be sent directly to the Admin API for validation.
	// Reuse KIC translator that works both for traditional and expressions router to use exactly the same logic.
	// It does more things than needed for validation, hence logger and store are mocked here.
	return false, ""
}

func validationMsg(errMsgs []string) string { _ = "STUB: not implemented"; return "" }

func validateHTTPRouteTimeoutBackendRequest(httproute *gatewayapi.HTTPRoute) error {
	_ = "STUB: not implemented"
	// TODO: remove the validate after we figure out how to handle granular timeout settings
	// (allowing setting timeouts per rule and not enforcing the same timeout for every HTTPRoute's rule).
	// https://github.com/Kong/kubernetes-ingress-controller/issues/5451
	return nil
}
