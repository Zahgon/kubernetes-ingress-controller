//go:build integration_tests

package isolated

import (
	"context"
	"testing"

	"sigs.k8s.io/e2e-framework/pkg/envconf"
)

func SkipIfRouterNotExpressions(ctx context.Context, t *testing.T, _ *envconf.Config) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func SkipIfEnterpriseNotEnabled(ctx context.Context, t *testing.T, _ *envconf.Config) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func SkipIfDBBacked(ctx context.Context, t *testing.T, _ *envconf.Config) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}
