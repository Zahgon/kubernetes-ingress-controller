package containers

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

const (
	kongAdminPort       = "8001"
	kongProxyPort       = "8000"
	defaultRouterFlavor = "expressions"
)

type KongOpt func(*testcontainers.ContainerRequest)

func KongWithRouterFlavor(flavor string) KongOpt { _ = "STUB: not implemented"; return *new(KongOpt) }

func KongWithDBMode(networkName string) KongOpt { _ = "STUB: not implemented"; return *new(KongOpt) }

func KongWithNetwork(networkName string) KongOpt { _ = "STUB: not implemented"; return *new(KongOpt) }

// Kong represents a docker container running Kong.
type Kong struct {
	container testcontainers.Container
}

// NewKong spawns a docker container running Kong (its image is determined by environment variables).
// It sets up a cleanup function that will terminate the container when the test finishes.
func NewKong(ctx context.Context, t *testing.T, opts ...KongOpt) Kong {
	_ = "STUB: not implemented"
	return *new(Kong)
}

//nolint:contextcheck
// If the container is already terminated, we don't need to terminate it again.

// AdminURL returns the admin API URL of the Kong container reachable from the host machine.
func (c Kong) AdminURL(ctx context.Context, t *testing.T) string {
	_ = "STUB: not implemented"
	return ""
}

// ProxyURL returns the proxy URL of the Kong container reachable from the host machine.
func (c Kong) ProxyURL(ctx context.Context, t *testing.T) string {
	_ = "STUB: not implemented"
	return ""
}

func (c Kong) Terminate(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// kongImageUnderTest returns the Kong image to be used for integration tests. If both TEST_KONG_IMAGE and
// TEST_KONG_TAG are set, it will return the image and tag specified by them. Otherwise, it will return
// the default image (kong:latest or kong/kong-gateway if EE tests enabled).
func kongImageUnderTest() string { _ = "STUB: not implemented"; return "" }
