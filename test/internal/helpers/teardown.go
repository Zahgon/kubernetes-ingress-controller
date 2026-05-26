package helpers

import (
	"context"
	"testing"

	"github.com/kong/kubernetes-testing-framework/pkg/clusters"
)

// TeardownCluster dumps the diagnostics from the test cluster if the test failed
// and performs a cluster removal.
func TeardownCluster(ctx context.Context, t *testing.T, cluster clusters.Cluster) {
	_ = "STUB: not implemented"
	return
}

// RemoveCluster removes the cluster if it was created by the test suite.
// Pass desired timeout through context.
func RemoveCluster(ctx context.Context, cluster clusters.Cluster) error {
	_ = "STUB: not implemented"
	return nil
}

// DumpDiagnosticsIfFailed dumps the diagnostics and returns the outpur directory if the test failed.
func DumpDiagnosticsIfFailed(ctx context.Context, t *testing.T, cluster clusters.Cluster) string {
	_ = "STUB: not implemented"
	return ""
}
