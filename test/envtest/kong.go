package envtest

import (
	"context"
	"testing"

	"github.com/kong/kubernetes-ingress-controller/v3/test/kongintegration/containers"
)

// runKongEnterprise runs a Kong EE container using the version from `test_dependencies.yaml`.
func runKongEnterprise(ctx context.Context, t *testing.T) containers.Kong {
	_ = "STUB: not implemented"
	// Get the Kong Gateway version to use for the test from `test_dependencies.yaml` file.
	return *new(containers.Kong)
}

// Prepare the container config modifier to set the Kong Gateway version.

// runKongGatewayWithoutStickySessionsSupport runs a Kong Gateway container that does
// not support sticky sessions, since every version >= 3.11.0 supports sticky sessions.
func runKongGatewayWithoutStickySessionsSupport(ctx context.Context, t *testing.T) containers.Kong {
	_ = "STUB: not implemented"
	// Get the Kong Gateway version to use for the test from `test_dependencies.yaml` file.
	return *new(containers.Kong)
}

// Prepare the container config modifier to set the Kong Gateway version.
