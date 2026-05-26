package konnect

import (
	"testing"

	sdkkonnectgo "github.com/Kong/sdk-konnect-go"
)

// SkipIfMissingRequiredKonnectEnvVariables skips the test if the required Konnect environment variables are missing.
func SkipIfMissingRequiredKonnectEnvVariables(t *testing.T) { _ = "STUB: not implemented"; return }

// accessToken returns the access token to be used for Konnect API requests.
func accessToken() string { _ = "STUB: not implemented"; return "" }

// konnectControlPlaneAdminAPIBaseURL returns the base URL for Konnect Control Plane Admin API.
// NOTE: This is a temporary solution until we migrate all the Konnect API calls to the new SDK.
func konnectControlPlaneAdminAPIBaseURL() string { _ = "STUB: not implemented"; return "" }

func serverURLOpt() sdkkonnectgo.SDKOption {
	_ = "STUB: not implemented"
	return *new(sdkkonnectgo.SDKOption)
}
