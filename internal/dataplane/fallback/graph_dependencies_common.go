package fallback

import (
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// resolveObjectDependenciesPlugin resolves KongPlugin and KongClusterPlugin dependencies for an arbitrary object
// that refers them in its annotations.
func resolveObjectDependenciesPlugin(cache store.CacheStores, obj client.Object) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// KongPlugin is tied to a namespace.

// A namespaced KongPlugin resource takes priority over a KongClusterPlugin with the same name
// source: https://docs.konghq.com/kubernetes-ingress-controller/latest/concepts/custom-resources/#kongclusterplugin
// so it's desired to skip the KongClusterPlugin lookup if a KongPlugin is found.

// KongClusterPlugin is global.

// resolveDependenciesForServiceLikeObj resolves potential dependencies for a Service-like objects use for Service or KongServiceFacade.
// Potential dependencies are:
// - KongPlugin
// - KongClusterPlugin
// - KongUpstreamPolicy.
func resolveDependenciesForServiceLikeObj(cache store.CacheStores, obj client.Object) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// fetchSecret retrieves a Secret object as client.Object from the cache.
func fetchSecret(cache store.CacheStores, nn k8stypes.NamespacedName) (client.Object, bool) {
	_ = "STUB: not implemented"
	return *new(client.Object), false
}
