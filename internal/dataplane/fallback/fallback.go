package fallback

import (
	"github.com/go-logr/logr"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

type CacheGraphProvider interface {
	// CacheToGraph returns a new ConfigGraph instance built from the given cache snapshot.
	CacheToGraph(cache store.CacheStores) (*ConfigGraph, error)
}

// Generator is responsible for generating fallback cache snapshots.
type Generator struct {
	cacheGraphProvider CacheGraphProvider
	logger             logr.Logger
}

func NewGenerator(cacheGraphProvider CacheGraphProvider, logger logr.Logger) *Generator {
	_ = "STUB: not implemented"
	return nil
}

// GenerateExcludingBrokenObjects generates a new cache snapshot that excludes all objects that depend on the broken objects.
func (g *Generator) GenerateExcludingBrokenObjects(
	cache store.CacheStores,
	brokenObjects []ObjectHash,
) (store.CacheStores, GeneratedCacheMetadata, error) {
	_ = "STUB: not implemented"
	return *new(store.CacheStores), *new(GeneratedCacheMetadata), nil
}

func (g *Generator) GenerateBackfillingBrokenObjects(
	currentCache store.CacheStores,
	lastValidCacheSnapshot *store.CacheStores,
	brokenObjects []ObjectHash,
) (store.CacheStores, GeneratedCacheMetadata, error) {
	_ = "STUB: not implemented"
	return *new(store.CacheStores), *new(GeneratedCacheMetadata), nil
}

// Build a graph from the current cache.

// Take a snapshot of the current cache to use as a fallback.

// Exclude the affected objects from the fallback cache. Also, collect all the affected objects as they will be
// subjects of backfilling.

// Build a graph from the last valid cache snapshot.

// Backfill the affected objects from the last valid cache snapshot.
