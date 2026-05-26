package util

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Type conversion Utilities
// -----------------------------------------------------------------------------

// StringToTypedPtr converts a string to pointer to a typed designated by the provided type parameter.
func StringToTypedPtr[
	TT *T,
	T ~string,
](s string) TT {
	_ = "STUB: not implemented"
	return *

	// StringToGatewayAPIKindPtr converts a string to a *gatewayapi.Kind.
	new(TT)
}

func StringToGatewayAPIKindPtr(kind string) *gatewayapi.Kind { _ = "STUB: not implemented"; return nil }
