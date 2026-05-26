package helpers

import (
	"context"
	"testing"

	"github.com/kong/kubernetes-testing-framework/pkg/clusters"
	"github.com/kong/kubernetes-testing-framework/pkg/environments"
	corev1 "k8s.io/api/core/v1"
)

// Setup is a test helper function which:
//   - creates a cluster cleaner which will be used to to clean up test resources
//     automatically after the test finishes and creates a new namespace for the test
//     to use.
//   - creates a namespace for the provided test and adds it to the cleaner for
//     automatic cleanup using the previously created cleaner.
//
// TODO move this into a shared library https://github.com/Kong/kubernetes-testing-framework/issues/302
func Setup(ctx context.Context, t *testing.T, env environments.Environment) (*corev1.Namespace, *clusters.Cleaner) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:contextcheck
// We still want to dump the diagnostics and perform the cleanup so use
// a separate context.
