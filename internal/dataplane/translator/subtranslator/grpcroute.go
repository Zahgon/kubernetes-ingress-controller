package subtranslator

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

func getGRPCMatchDefaults() (
	map[gatewayapi.GRPCMethodMatchType]string,
	map[gatewayapi.GRPCMethodMatchType]string,
) {
	_ = "STUB: not implemented"
	// Kong routes derived from a GRPCRoute use a path composed of the match's gRPC service and method
	// If either the service or method is omitted, there is a default regex determined by the match type
	// https://gateway-api.sigs.k8s.io/geps/gep-1016/#matcher-types describes the defaults
	return nil, nil
}

// default path components for the GRPC service

// default path components for the GRPC method

func GenerateKongRoutesFromGRPCRouteRule(
	grpcroute *gatewayapi.GRPCRoute,
	ruleNumber int,
	storer store.Storer,
) []kongstate.Route {
	_ = "STUB: not implemented"
	return nil
}

// Gather the K8s object information and hostnames from the GRPCRoute.

// Kong Route expects to have for gRPC, at least one of Hosts, Headers or Paths fields set.
// For no matches it can be a catch-all or route based on hostnames.

// Match based on hostnames.

// No hostnames configured, so this is a catch-all.
// https://docs.konghq.com/gateway/latest/production/configuring-a-grpc-service/#single-grpc-service-and-route

// Rule matches are configured, hostname may be specified too.

// -----------------------------------------------------------------------------
// Translate GRPCRoute - Utils
// -----------------------------------------------------------------------------

// getGRPCRouteHostnamesAsSliceOfStringPointers translates the hostnames defined
// in an GRPCRoute specification into a []*string slice, which is the type required
// by kong.Route{}.
// The hostname field is optional. If not specified, the configured value will be obtained from parentRefs.
func getGRPCRouteHostnamesAsSliceOfStringPointers(grpcroute *gatewayapi.GRPCRoute, storer store.Storer) []*string {
	_ = "STUB: not implemented"
	return nil
}

// If no hostnames are specified, we will use the hostname from the Gateway
// that the GRPCRoute is attached to.

// we only care about Gateways

// As parentRef has already been validated before, the error here will not actually occur.
// This is where defensive programming takes place.

// TODO: Add logging.
// https://github.com/Kong/kubernetes-ingress-controller/pull/6166#discussion_r1631250776

func generateTagsForGRPCRoute(grpcroute *gatewayapi.GRPCRoute) []*string {
	_ = "STUB: not implemented"
	return nil
}
