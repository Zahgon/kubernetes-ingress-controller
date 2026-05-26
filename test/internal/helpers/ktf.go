package helpers

import (
	"context"

	"github.com/kong/kubernetes-testing-framework/pkg/clusters/addons/kong"
)

// GenerateKongBuilder returns a Kong KTF addon builder, a string slice
// of controller arguments needed to interact with the addon and an error.
func GenerateKongBuilder(_ context.Context) (*kong.Builder, []string, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Use bitnamilegacy/postgresql since the bitnami/postgresql repository is gone.

// GenerateKongBuilderWithController generates a Kong builder that installs both KIC and Kong gateway.
func GenerateKongBuilderWithController() (*kong.Builder, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Use bitnamilegacy/postgresql since the bitnami/postgresql repository is gone.
