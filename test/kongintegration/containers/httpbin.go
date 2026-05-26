package containers

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

// HTTPBin represents a docker container running the `kong/httpbin`.
type HTTPBin struct {
	container testcontainers.Container
}

// NewHTTPBin spawns a docker container running the `kong/httpbin` which can be used for proxy routing testing.
func NewHTTPBin(ctx context.Context, t *testing.T) HTTPBin {
	_ = "STUB: not implemented"
	return *new(HTTPBin)
}

//nolint:contextcheck

// IP returns the IP address of the HTTPBin container reachable from the docker network.
// Can be used to configure Kong services.
func (h HTTPBin) IP(ctx context.Context, t *testing.T) string { _ = "STUB: not implemented"; return "" }
