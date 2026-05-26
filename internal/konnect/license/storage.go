package license

import (
	"context"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/license"
)

const (
	// licenseResourceNamePrefix is the prefix of the secret name storing the konnect license.
	licenseResourceNamePrefix = "konnect-license-"
	// secretKeyPayload is the key to store the payload of the license in the secret.
	secretKeyPayload = "payload"
	// secretKeyID is the key to store the ID of the license.
	secretKeyID = "id"
	// secretKeyUpdatedAt is the key to store updated time of the license.
	secretKeyUpdatedAt = "updated_at"
)

// Storer is used to store license fetched from Konnect or to load it from said storage.
type Storer interface {
	Store(context.Context, license.KonnectLicense) error
	Load(context.Context) (license.KonnectLicense, error)
}

// SecretLicenseStore is the storage used to store the Konnect license. This store uses
// the CP ID, a predefined prefix and the provided namespace to designate the target Secret
// which will be used for storage.
type SecretLicenseStore struct {
	cl             client.Client
	namespace      string
	controlPlaneID string
}

var _ Storer = &SecretLicenseStore{}

//+kubebuilder:rbac:groups="",resources=secrets,verbs=create;get;update

// NewSecretLicenseStore creates a storage to store Konnect license to a secret.
func NewSecretLicenseStore(cl client.Client, namespace, controlPlaneID string) *SecretLicenseStore {
	_ = "STUB: not implemented"
	return nil
}

// Store stores license to the secret `konnect-license-<cpid>`.
func (s *SecretLicenseStore) Store(ctx context.Context, l license.KonnectLicense) error {
	_ = "STUB: not implemented"
	return nil
}

// Create the secret in case that the secret is not found.

// Add label to mark that the secret is managed by KIC.

// Load loads the license from the secret from secret `konnect-license-<cpid>`.
func (s *SecretLicenseStore) Load(
	ctx context.Context,
) (license.KonnectLicense, error) {
	_ = "STUB: not implemented"
	return *new(license.KonnectLicense), nil
}
