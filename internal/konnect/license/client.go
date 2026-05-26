package license

import (
	"context"
	"net/http"

	"github.com/go-logr/logr"
	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/license"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// Client interacts with the Konnect license API.
type Client struct {
	logger         logr.Logger
	address        string
	controlPlaneID string
	httpClient     *http.Client

	enableLicenseStorage bool
	licenseStore         Storer
}

// KICLicenseAPIPathPattern is the path pattern for KIC license operations.
var KICLicenseAPIPathPattern = "%s/kic/api/control-planes/%s/v1/licenses"

// NewClient creates a License API Konnect client.
func NewClient(cfg managercfg.KonnectConfig, logger logr.Logger) (*Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Client) WithLicenseStore(licenseStore Storer) *Client {
	_ = "STUB: not implemented"
	return nil
}

func (c *Client) kicLicenseAPIEndpoint() string { _ = "STUB: not implemented"; return "" }

func (c *Client) Get(ctx context.Context) (mo.Option[license.KonnectLicense], error) {
	_ = "STUB: not implemented"
	// Make a request to the Konnect license API to list all licenses.
	return nil, nil
}

// Convert the response to a KonnectLicense - we're expecting only one license.

// isOKStatusCode returns true if the input HTTP status code is 2xx, in [200,300).
func isOKStatusCode(code int) bool { _ = "STUB: not implemented"; return false }

// listLicenses calls the Konnect license API to list all licenses.
func (c *Client) listLicenses(ctx context.Context) (*ListLicenseResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// 404 means no license is found which is a valid response.

// listLicensesResponseToKonnectLicense converts a ListLicenseResponse to a KonnectLicense.
// It validates the response and returns an error if the response is invalid.
func listLicensesResponseToKonnectLicense(response *ListLicenseResponse) (mo.Option[license.KonnectLicense], error) {
	_ = "STUB: not implemented"
	return nil,

		// If the response is nil, it means no license was found.
		nil
}

// We're expecting only one license.
