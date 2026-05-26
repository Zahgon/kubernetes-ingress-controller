package mocks

import (
	"context"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
)

// AdminAPIClientFactory is a mock implementation of adminapi.ClientFactory.
type AdminAPIClientFactory struct {
	errorsToReturn map[string]error // map from address to error
}

func NewAdminAPIClientFactory(errorsToReturn map[string]error) *AdminAPIClientFactory {
	_ = "STUB: not implemented"
	return nil
}

func (m *AdminAPIClientFactory) CreateAdminAPIClient(_ context.Context, api adminapi.DiscoveredAdminAPI) (*adminapi.Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
