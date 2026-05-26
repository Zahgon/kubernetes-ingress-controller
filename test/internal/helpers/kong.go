package helpers

import (
	"context"
	"net/url"

	"github.com/blang/semver/v4"
	"github.com/kong/go-kong/kong"

	dpconf "github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/config"
)

// GetKongRootConfig gets version and root configurations of Kong from / endpoint of the provided Admin API URL.
func GetKongRootConfig(ctx context.Context, proxyAdminURL *url.URL, kongTestPassword string) (map[string]any, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetKongVersion returns kong version using the provided Admin API URL.
func GetKongVersion(ctx context.Context, proxyAdminURL *url.URL, kongTestPassword string) (kong.Version, error) {
	_ = "STUB: not implemented"
	return *new(kong.Version), nil
}

// ValidateMinimalSupportedKongVersion returns version of Kong Gateway running at the provided Admin API URL.
// In case the version is below the minimal supported version versions.KICv3VersionCutoff (3.4.1), it returns an error.
func ValidateMinimalSupportedKongVersion(ctx context.Context, proxyAdminURL *url.URL, kongTestPassword string) (kong.Version, error) {
	_ = "STUB: not implemented"
	return *new(kong.Version), nil
}

type TooOldKongGatewayError struct {
	actualVersion   semver.Version
	expectedVersion semver.Version
}

func (e TooOldKongGatewayError) Error() string { _ = "STUB: not implemented"; return "" }

// GetKongDBMode returns kong dbmode using the provided Admin API URL.
func GetKongDBMode(ctx context.Context, proxyAdminURL *url.URL, kongTestPassword string) (dpconf.DBMode, error) {
	_ = "STUB: not implemented"
	return *new(dpconf.DBMode), nil
}

// GetKongRouterFlavor gets router flavor of Kong using the provided Admin API URL.
func GetKongRouterFlavor(ctx context.Context, proxyAdminURL *url.URL, kongTestPassword string) (dpconf.RouterFlavor, error) {
	_ = "STUB: not implemented"
	return *new(dpconf.RouterFlavor), nil
}

// GetKongLicenses fetches all licenses applied to Kong gateway.
func GetKongLicenses(ctx context.Context, proxyAdminURL *url.URL, kongTestPassword string) ([]*kong.License, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
