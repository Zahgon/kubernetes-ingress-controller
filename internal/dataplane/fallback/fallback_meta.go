package fallback

import (
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// GeneratedCacheMetadata contains metadata generated during the fallback process.
type GeneratedCacheMetadata struct {
	// BrokenObjects are objects that were reported as broken by the Kong Admin API.
	BrokenObjects []ObjectHash
	// ExcludedObjects are objects that were excluded from the fallback configuration as they were broken or either of their
	// dependencies was broken.
	ExcludedObjects []AffectedCacheObjectMetadata
	// BackfilledObjects are objects that were backfilled from the last valid cache state as they were broken or either of
	// their dependencies was broken.
	BackfilledObjects []AffectedCacheObjectMetadata
}

// GeneratedCacheMetadataCollector is a collector for cache metadata generated during the fallback process.
// It's primarily used to deduplicate the metadata and make it easier to work with.
type GeneratedCacheMetadataCollector struct {
	brokenObjects     []ObjectHash
	excludedObjects   map[ObjectHash]AffectedCacheObjectMetadata
	backfilledObjects map[ObjectHash]AffectedCacheObjectMetadata
}

// AffectedCacheObjectMetadata contains an object and a list of objects that caused it to be excluded or backfilled
// during the fallback process.
type AffectedCacheObjectMetadata struct {
	Object         client.Object
	CausingObjects []ObjectHash
}

// NewGenerateCacheMetadataCollector creates a new GeneratedCacheMetadataCollector instance.
func NewGenerateCacheMetadataCollector(brokenObjects ...ObjectHash) *GeneratedCacheMetadataCollector {
	_ = "STUB: not implemented"
	return nil
}

// CollectExcluded collects an excluded object (an object that was excluded from the fallback configuration as it was
// broken or one of its dependencies was broken).
func (m *GeneratedCacheMetadataCollector) CollectExcluded(excluded client.Object, causing ObjectHash) {
	_ = "STUB: not implemented"
	return
}

// CollectBackfilled collects a backfilled object (an object that was backfilled from the last valid cache state as that or
// one of its dependencies was broken).
func (m *GeneratedCacheMetadataCollector) CollectBackfilled(backfilled client.Object, causing ObjectHash) {
	_ = "STUB: not implemented"
	return
}

// Metadata generates the final cache metadata from the collected data.
func (m *GeneratedCacheMetadataCollector) Metadata() GeneratedCacheMetadata {
	_ = "STUB: not implemented"
	return *new(GeneratedCacheMetadata)
}
