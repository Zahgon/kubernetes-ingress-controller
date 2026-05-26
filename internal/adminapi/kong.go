package adminapi

import (
	"context"
	"net/http"

	"github.com/kong/go-kong/kong"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// KongClientNotReadyError is returned when the Kong client is not ready to be used yet.
// This can happen if the Kong Admin API is not reachable, or if it's reachable but `GET /status` does not return 200.
type KongClientNotReadyError struct {
	Err error
}

func (e KongClientNotReadyError) Error() string { _ = "STUB: not implemented"; return "" }

func (e KongClientNotReadyError) Unwrap() error { _ = "STUB: not implemented"; return nil }

type KongGatewayUnsupportedVersionError struct {
	msg string
}

func (e KongGatewayUnsupportedVersionError) Error() string { _ = "STUB: not implemented"; return "" }

// NewKongAPIClient returns a Kong API client for a given root API URL.
// It ensures that proper User-Agent is set. Do not use kong.NewClient directly.
func NewKongAPIClient(adminURL string, kongAdminAPIConfig managercfg.AdminAPIClientConfig, kongAdminToken string) (*kong.Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:forbidigo

// NewKongClientForWorkspace returns a Kong API client for a given root API URL and workspace.
// It ensures that the client is ready to be used by performing a status check, returns KongClientNotReadyError if not
// or KongGatewayUnsupportedVersionError if it can't check Kong Gateway's version or it is not >= 3.4.1.
// If the workspace does not already exist, NewKongClientForWorkspace will create it.
func NewKongClientForWorkspace(
	ctx context.Context, adminURL string, wsName string, kongAdminAPIConfig managercfg.AdminAPIClientConfig, kongAdminToken string,
) (*Client, error) {
	_ = "STUB: not implemented"
	// Create the base client, and if no workspace was provided then return that.
	return nil, nil
}

// Ensure that the client is ready to be used by performing a status check.
// Only run the check when workspace is not given,
// because the client may not be granted to call /status and only allowed to access the given workspace.

// If a workspace was provided, verify whether or not it exists.

// If the provided workspace does not exist, for convenience we create it.

// Ensure that we set the workspace appropriately.

// Now that we have set the workspace, ensure that the client is ready
// to be used with said workspace.

const (
	HeaderNameAdminToken = "Kong-Admin-Token"
)

// makeHTTPClient returns an HTTP client with the specified mTLS/headers configuration.
func makeHTTPClient(opts managercfg.AdminAPIClientConfig, kongAdminToken string) (*http.Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:gosec

func prepareHeaders(headers []string, kongAdminToken string) []string {
	_ = "STUB: not implemented"
	return nil
}
