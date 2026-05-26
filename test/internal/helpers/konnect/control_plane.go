package konnect

import (
	"context"
	"testing"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
)

// CreateTestControlPlane creates a control plane to be used in tests. It returns the created control plane's ID.
// It also sets up a cleanup function for it to be deleted.
func CreateTestControlPlane(ctx context.Context, t *testing.T) string {
	_ = "STUB: not implemented"
	return ""
}

//nolint:contextcheck

// Since Konnect authorization v2 supports cleanup of roles after control plane deleted, we do not need to delete them manually.

func generateTestKonnectControlPlaneDescription(t *testing.T) string {
	_ = "STUB: not implemented"
	return ""
}

// CreateKonnectAdminAPIClient creates an *kong.Client that will communicate with Konnect Control Plane's Admin API.
func CreateKonnectAdminAPIClient(t *testing.T, cpID, cert, key string) *adminapi.KonnectClient {
	_ = "STUB: not implemented"
	return nil
}
