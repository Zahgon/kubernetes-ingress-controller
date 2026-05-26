package fallback

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// DefaultCacheGraphProvider is a default implementation of the CacheGraphProvider interface.
type DefaultCacheGraphProvider struct{}

func NewDefaultCacheGraphProvider() *DefaultCacheGraphProvider {
	_ = "STUB: not implemented"
	return nil
}

// CacheToGraph creates a new ConfigGraph from the given cache stores. It adds all objects
// from the cache stores to the graph as vertices as well as edges between objects and their dependencies
// resolved by the ResolveDependencies function.
func (p DefaultCacheGraphProvider) CacheToGraph(c store.CacheStores) (*ConfigGraph, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Should not happen since all objects in the cache are client.Objects, but better safe than sorry.

// Add the object to the graph. It can happen that the object is already in the graph (i.e. was already added
// as a dependency of another object), in which case we ignore the error.

// Add the object's dependencies to the graph.

// Add the dependency to the graph in case it wasn't added before. If it was added before, we ignore the
// error.

// Add an edge from a dependency to the object. If the edge was already added before, we ignore the error.
// It's on purpose that we add the edge from the dependency to the object, as it makes it easier to traverse
// the graph from the object to its dependants once it is broken.
