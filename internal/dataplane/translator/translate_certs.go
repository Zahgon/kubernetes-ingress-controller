package translator

import (
	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
)

func getCertFromSecret(secret *corev1.Secret) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

type certWrapper struct {
	identifier        string
	cert              kong.Certificate
	snis              []string
	CreationTimestamp metav1.Time
}

func (t *Translator) getGatewayCerts() []certWrapper { _ = "STUB: not implemented"; return nil }

// Skip the gateway when the gateway's GatewayClass is not controlled by the KIC instance.

// Check if listener is marked as programmed when the gateway's GatewayClass has the "Unmanaged" annotation.
// If the GatewayClass does not have the annotation, the gateway is considered to be managed by other components (for example Kong Operator),
// so we do not check the "Programmed" condition before extracting the certificate from the listener
// to prevent unexpected deletion of certificates when the instance is managed by Kong Operator.

// TODO support cert_alt and key_alt if there are 2 SecretObjectReferences
// https://github.com/Kong/kubernetes-ingress-controller/issues/2604

// determine the Secret Namespace

// check reference grant before translating certificate
// if the certificate is in the same namespace of the gateway, no ReferenceGrant is needed
// the check about if listener is marked as programmed happens only for "unmanaged" gateways, see above
// https://github.com/Kong/kubernetes-ingress-controller/pull/7666

// retrieve the Secret and extract the PEM strings

// determine the SNI

// create a Kong certificate, wrap it in metadata, and add it to the certs slice

func (t *Translator) getCerts(secretsToSNIs SecretNameToSNIs) []certWrapper {
	_ = "STUB: not implemented"
	return nil
}

type certIDToMergedCertID map[string]string

type identicalCertIDSet struct {
	mergedCertID string
	certIDs      []string
}

func mergeCerts(logger logr.Logger, certLists ...[]certWrapper) ([]kongstate.Certificate, certIDToMergedCertID) {
	_ = "STUB: not implemented"
	return nil, *new(certIDToMergedCertID)
}

// multiple Secrets that contain identical certificates are collapsed, because we only create one
// Kong resource for a given cert+key pair. however, because we reuse the Secret ID and creation time
// for the Kong resource equivalents, the selection of those needs to be deterministic to avoid
// pointless configuration updates

// although we use current in the end, we only warn/exclude on new ones here. SNIs already in the slice
// have already been vetted by some previous iteration and /are/ in the seen list, but they're in the seen
// list because the current we retrieved from certsSeen added them

// TODO this should really log information about the requesting Listener or Ingress-like, which is
// what binds the SNI to a given Secret. Knowing the Secret ID isn't of great use beyond knowing
// what cert will be served. however, the secretToSNIs input to getCerts does not provide this info
// https://github.com/Kong/kubernetes-ingress-controller/issues/2605
