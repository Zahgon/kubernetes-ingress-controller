package adminapi

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

func NewKongClientForKonnectControlPlane(c managercfg.KonnectConfig) (*KonnectClient, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Set the Doer to KonnectHTTPDoer to decorate the HTTP client Do method with tracing information.

// EnsureKonnectConnection ensures that the client is able to connect to Konnect.
func EnsureKonnectConnection(ctx context.Context, client *kong.Client, logger logr.Logger) error {
	_ = "STUB: not implemented"
	return nil
}

// Call an arbitrary endpoint that should return no error.

// KonnectHTTPDoer is a Doer implementation to be used with Konnect Admin API client. It decorates the HTTP client Do
// method with extracting tracing information from the response headers and logging it for correlation with traces in
// DataDog.
func KonnectHTTPDoer() kong.Doer { _ = "STUB: not implemented"; return *new(kong.Doer) }

// KonnectClientFactory is a factory to create KonnectClient instances.
type KonnectClientFactory struct {
	konnectConfig managercfg.KonnectConfig
	logger        logr.Logger
}

// NewKonnectClientFactory creates a new KonnectClientFactory instance.
func NewKonnectClientFactory(konnectConfig managercfg.KonnectConfig, logger logr.Logger) *KonnectClientFactory {
	_ = "STUB: not implemented"
	return nil
}

// NewKonnectClient create a new KonnectClient instance, ensuring the connection to Konnect Admin API.
// Please note it may block for a few seconds while trying to connect to Konnect Admin API.
func (f *KonnectClientFactory) NewKonnectClient(ctx context.Context) (*KonnectClient, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
