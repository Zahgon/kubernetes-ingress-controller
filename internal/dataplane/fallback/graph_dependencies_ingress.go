package fallback

import (
	netv1 "k8s.io/api/networking/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// resolveIngressDependencies resolves potential dependencies for an Ingress object:
// - IngressClass
// - Service
// - KongServiceFacade
// - KongUpstreamPolicy
// - KongPlugin
// - KongClusterPlugin.
func resolveIngressDependencies(cache store.CacheStores, ingress *netv1.Ingress) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveIngressDependenciesIngressClass resolves IngressClass dependencies for an Ingress object.
func resolveIngressDependenciesIngressClass(cache store.CacheStores, ingress *netv1.Ingress) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// IngressClass can be referenced by the Ingress object in two ways:
// 1. Using the IngressClassName field.

// 2. Using the annotation in the Ingress object.

// No IngressClass reference was found.

// resolveIngressDependenciesService resolves Service and KongServiceFacade dependencies for an Ingress object.
func resolveIngressDependenciesService(cache store.CacheStores, ingress *netv1.Ingress) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveIngressDependenciesKongUpstreamPolicy resolves KongUpstreamPolicy dependencies for an Ingress object.
func resolveIngressDependenciesKongUpstreamPolicy(cache store.CacheStores, ingress *netv1.Ingress) []client.Object {
	_ = "STUB: not implemented"
	return nil
}
