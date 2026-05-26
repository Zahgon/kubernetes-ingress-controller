package deckgen

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/kong/go-database-reconciler/pkg/file"
	"github.com/kong/go-kong/kong"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
)

// StubUpstreamName is a name of a stub upstream that is created when the configuration is empty.
const StubUpstreamName = "kong"

type PluginSchemaStore interface {
	Schema(ctx context.Context, pluginName string) (map[string]any, error)
}

// GenerateDeckContentParams is the parameters used to generate deck contents.
type GenerateDeckContentParams struct {
	SelectorTags     []string
	ExpressionRoutes bool
	PluginSchemas    PluginSchemaStore

	// AppendStubEntityWhenConfigEmpty indicates whether to append a stub entity to the configuration when
	// the configuration is empty. It is used to workaround behavior in Kong where sending an empty configuration
	// does not make its `GET /status/ready` endpoint return 200s.
	AppendStubEntityWhenConfigEmpty bool
}

// ToDeckContent generates a decK configuration from `k8sState` and auxiliary parameters.
func ToDeckContent(
	ctx context.Context,
	logger logr.Logger,
	k8sState *kongstate.KongState,
	params GenerateDeckContentParams,
) *file.Content {
	_ = "STUB: not implemented"
	return nil
}

// If a consumer with no username and no custom_id is provided deck wont be able to process it,
// but we shouldn't fail the rest of the deckgen either or this will result in one bad consumer
// being capable of stopping all updates to the Kong Admin API.
// This shouldn't happen as we enforce either of those field being present in CRD CEL validation rules.

// convert vaults.

func fillRoute(route *kong.Route, expressionRoutes bool) { _ = "STUB: not implemented"; return }

func fillUpstream(upstream *kong.Upstream) { _ = "STUB: not implemented"; return }

func fillPlugin(ctx context.Context, plugin *file.FPlugin, schemas PluginSchemaStore) error {
	_ = "STUB: not implemented"
	return nil
}

// TODO read this from the schema endpoint
