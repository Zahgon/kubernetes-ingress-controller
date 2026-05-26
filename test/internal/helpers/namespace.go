package helpers

import (
	"context"
	"testing"

	"github.com/kong/kubernetes-testing-framework/pkg/environments"
	corev1 "k8s.io/api/core/v1"
)

// Namespace provides the Namespace provisioned for each test case given their t.Name as the "testCase".
func Namespace(ctx context.Context, t *testing.T, env environments.Environment) *corev1.Namespace {
	_ = "STUB: not implemented"
	return nil
}

//nolint:contextcheck
// Use context.Background() to ensure the namespace got removed when ctx
// gets cancelled.
