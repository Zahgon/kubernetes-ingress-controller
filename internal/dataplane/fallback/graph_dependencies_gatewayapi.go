package fallback

import (
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// resolveHTTPRouteDependencies resolves potential dependencies for a given HTTPRoute object:
// - Service
// - KongPlugin
// - KongClusterPlugin.
func resolveHTTPRouteDependencies(cache store.CacheStores, route *gatewayapi.HTTPRoute) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveTCPRouteDependencies resolves potential dependencies for a given TCPRoute object:
// - Service
// - KongPlugin
// - KongClusterPlugin.
func resolveTCPRouteDependencies(cache store.CacheStores, route *gatewayapi.TCPRoute) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveUDPRouteDependencies resolves potential dependencies for a given UDPRoute object:
// - Service
// - KongPlugin
// - KongClusterPlugin.
func resolveUDPRouteDependencies(cache store.CacheStores, route *gatewayapi.UDPRoute) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveTLSRouteDependencies resolves potential dependencies for a given TLSRoute object:
// - Service
// - KongPlugin
// - KongClusterPlugin.
func resolveTLSRouteDependencies(cache store.CacheStores, route *gatewayapi.TLSRoute) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveGRPCRouteDependencies resolves potential dependencies for a given GRPCRoute object:
// - Service
// - KongPlugin
// - KongClusterPlugin.
func resolveGRPCRouteDependencies(cache store.CacheStores, route *gatewayapi.GRPCRoute) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// gatewayAPIRoute is an interface that represents a GatewayAPI Route object.
type gatewayAPIRoute interface {
	client.Object
	*gatewayapi.HTTPRoute | *gatewayapi.TCPRoute | *gatewayapi.UDPRoute | *gatewayapi.TLSRoute | *gatewayapi.GRPCRoute
}

// resolveGatewayAPIRouteDependenciesBackendRefs resolves backend references for a given gatewayAPIRoute object.
func resolveGatewayAPIRouteDependenciesBackendRefs[T gatewayAPIRoute](cache store.CacheStores, route T, backendRefs []gatewayapi.BackendRef) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

func getHTTPRouteBackendRefs(route *gatewayapi.HTTPRoute) []gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return nil
}

func getTCPRouteBackendRefs(route *gatewayapi.TCPRoute) []gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return nil
}

func getUDPRouteBackendRefs(route *gatewayapi.UDPRoute) []gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return nil
}

func getTLSRouteBackendRefs(route *gatewayapi.TLSRoute) []gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return nil
}

func getGRPCRouteBackendRefs(route *gatewayapi.GRPCRoute) []gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return nil
}
