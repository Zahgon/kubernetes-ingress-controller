//go:build integration_tests

package isolated

import (
	"context"
	"testing"

	"sigs.k8s.io/e2e-framework/pkg/envconf"
)

// CreateNSForTest creates a random namespace with the runID as a prefix.
// It is stored in the context so that the deleteNSForTest routine can look it up and delete it.
func CreateNSForTest(ctx context.Context, cfg *envconf.Config, t *testing.T, runID string) (context.Context, error) {
	_ = "STUB: not implemented"

	// TODO: We could be tempted to use cfg.Client().Resources() here but when
	// running tests in parallel this causes a data race.
	// Related upstream issue: https://github.com/kubernetes-sigs/e2e-framework/issues/352
	return *new(context.Context), nil
}

// deleteNSForTest looks up the namespace corresponding to the given test and deletes it.
func deleteNSForTest(ctx context.Context, cfg *envconf.Config, t *testing.T, _ string) (context.Context, error) {
	_ = "STUB: not implemented"
	return *new(context.Context), nil
}

type (
	NamespaceCtxKey string
)

// getNamespaceKey returns the context key for a given test.
func getNamespaceKey(t *testing.T) NamespaceCtxKey {
	_ = "STUB: not implemented"

	// When we pass t.Name() from inside an `assess` step, the name is in the form TestName/Features/Assess
	return *new(NamespaceCtxKey)
}

// When pass t.Name() from inside a `testenv.BeforeEachTest` function, the name is just TestName

// GetNamespaceForT returns the namespace for a given test.
func GetNamespaceForT(ctx context.Context, t *testing.T) string {
	_ = "STUB: not implemented"
	return ""
}
