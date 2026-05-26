package translator

import (
	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// -----------------------------------------------------------------------------
// Translate Utilities - Gateway
// -----------------------------------------------------------------------------

// convertGatewayMatchHeadersToKongRouteMatchHeaders takes an input list of Gateway APIs HTTPHeaderMatch

// generateKongServiceFromBackendRefWithName translates backendRefs into a Kong service for use with the
// rules generated from a Gateway APIs route. The service name is provided by the caller.
func generateKongServiceFromBackendRefWithName(
	logger logr.Logger,
	storer store.Storer,
	rules *ingressRules,
	serviceName string,
	route client.Object,
	protocol string,
	backendRefs ...gatewayapi.BackendRef,
) (kongstate.Service, error) {
	_ = "STUB: not implemented"
	return *new(kongstate.Service), nil
}

// the service host needs to be a resolvable name due to legacy logic so we'll
// use the anchor backendRef as the basis for the name

// check if the service is already known, and if not create it

// In the context of the gateway API conformance tests, if there is no service for the backend,
// the response must have a status code of 500. Since The default behavior of Kong is returning 503
// if there is no backend for a service, we inject a plugin that terminates all requests with 500
// as status code

// generateKongServiceFromBackendRefWithRuleNumber translates backendRefs for rule ruleNumber into a Kong service for use with the
// rules generated from a Gateway APIs route. The service name is computed from route and ruleNumber by the function.
func generateKongServiceFromBackendRefWithRuleNumber(
	logger logr.Logger,
	storer store.Storer,
	rules *ingressRules,
	route client.Object,
	ruleNumber int,
	protocol string,
	backendRefs ...gatewayapi.BackendRef,
) (kongstate.Service, error) {
	_ = "STUB: not implemented"
	// the service name needs to uniquely identify this service given it's list of
	// one or more backends.
	return *new(kongstate.Service), nil
}

func applyExpressionToIngressRules(result *ingressRules) { _ = "STUB: not implemented"; return }
