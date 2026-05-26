package fallback

import (
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// ResolveDependencies resolves dependencies for a given object. Dependencies are all objects referenced by the
// given object. For example, an Ingress object might refer to an IngressClass, Services, Plugins, etc.
// Every supported object type should explicitly have a case in this function.
func ResolveDependencies(cache store.CacheStores, obj client.Object) ([]client.Object, error) {
	_ = "STUB: not implemented"
	return nil,

		// Standard Kubernetes objects.
		nil
}

// Gateway API objects.

// Kong specific objects.

// Object types that have no dependencies.
