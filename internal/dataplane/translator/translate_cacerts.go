package translator

import (
	"github.com/kong/go-kong/kong"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// getCACerts translates CA certificates Secrets to kong.CACertificates. It ensures every certificate's structure and
// validity. It skips Secrets that do not contain a valid certificate and reports translation failures for them.
func (t *Translator) getCACerts() []kong.CACertificate { _ = "STUB: not implemented"; return nil }

// intermediateT stores the object and its data for easier handling.
// intermediateT.data can come either from secret.Data (map[string]byte) or configmap.Data (map[string]string).

// Allow the certificate key to be named either "cert" or "ca.crt".

func toKongCACertificate(caCertBytes []byte, object client.Object, secretID string) (kong.CACertificate, error) {
	_ = "STUB: not implemented"
	return *new(kong.CACertificate), nil
}

// Re-encode a single clean CERTIFICATE PEM block to ensure only one is sent to Kong.

func getPluginsAssociatedWithCACertSecret(secretID string, storer store.Storer) []client.Object {
	_ = "STUB: not implemented"
	return nil
}
