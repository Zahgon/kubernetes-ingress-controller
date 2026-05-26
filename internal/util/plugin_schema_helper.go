package util

import (
	"context"

	"github.com/kong/go-kong/kong"
)

// PluginSchemaStore retrives a schema of a Plugin from Kong.
type PluginSchemaStore struct {
	client  *kong.Client
	schemas map[string]map[string]any
}

// NewPluginSchemaStore creates a PluginSchemaStore.
func NewPluginSchemaStore(client *kong.Client) *PluginSchemaStore {
	_ = "STUB: not implemented"
	return nil
}

// Schema retrives schema of a plugin.
// A cache is used to save the responses and subsequent queries are served from
// the cache.
func (p *PluginSchemaStore) Schema(ctx context.Context, pluginName string) (map[string]any, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// lookup in cache

// not present in cache, lookup
