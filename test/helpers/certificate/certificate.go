package certificate

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"

	"github.com/kong/kubernetes-ingress-controller/v3/test/consts"
)

type certificateOptions struct {
	CommonName        string
	DNSNames          []string
	CATrue            bool
	Expired           bool
	Usage             x509.KeyUsage
	MaxPathLen        int
	ParentCertificate *tls.Certificate
}

type SelfSignedCertificateOption func(certificateOptions) certificateOptions

func WithCommonName(commonName string) SelfSignedCertificateOption {
	_ = "STUB: not implemented"
	return *new(SelfSignedCertificateOption)
}

func WithDNSNames(dnsNames ...string) SelfSignedCertificateOption {
	_ = "STUB: not implemented"
	return *new(SelfSignedCertificateOption)
}

// WithCATrue allows to use returned certificate to sign other certificates (uses BasicConstraints extension).
func WithCATrue() SelfSignedCertificateOption {
	_ = "STUB: not implemented"
	return *new(SelfSignedCertificateOption)
}

// WithAlreadyExpired allows to generate an already expired certificate.
func WithAlreadyExpired() SelfSignedCertificateOption {
	_ = "STUB: not implemented"
	return *new(SelfSignedCertificateOption)
}

// WithMaxPathLen sets the MaxPathLen constraint in the certificate.
func WithMaxPathLen(maxLen int) SelfSignedCertificateOption {
	_ = "STUB: not implemented"
	return *new(SelfSignedCertificateOption)
}

// WithParent allows to sign the certificate with a parent certificate.
func WithParent(parent tls.Certificate) SelfSignedCertificateOption {
	_ = "STUB: not implemented"
	return *new(SelfSignedCertificateOption)
}

// MustGenerateCert generates a tls.Certificate struct to be used in TLS client/listener configurations.
// If no parent certificate is passed using WithParent option, the certificate is self-signed thus returned cert can be
// used as CA for it.
func MustGenerateCert(opts ...SelfSignedCertificateOption) tls.Certificate {
	_ = "STUB: not implemented"
	// Generate a new RSA private key.
	return *new(tls.Certificate)
}

// Create a self-signed X.509 certificate.

// If ParentCertificate is not provided, create a self-signed certificate.

// Create a tls.Certificate from the generated private key and certificate.

// MustGenerateCertPEMFormat generates a certificate and returns certificate and key in PEM format.
// If no parent certificate is passed using WithParent option, the certificate is self-signed thus returned cert can be
// used as CA for it.
func MustGenerateCertPEMFormat(opts ...SelfSignedCertificateOption) (cert []byte, key []byte) {
	_ = "STUB: not implemented"
	return nil, nil
}

// CertToPEMFormat converts a tls.Certificate to PEM format.
func CertToPEMFormat(tlsCert tls.Certificate) (cert []byte, key []byte) {
	_ = "STUB: not implemented"
	return nil, nil
}

var kongSystemServiceCert, kongSystemServiceKey = MustGenerateCertPEMFormat(
	WithCommonName(fmt.Sprintf("*.%s.svc", consts.ControllerNamespace)),
	WithDNSNames(fmt.Sprintf("*.%s.svc", consts.ControllerNamespace)),
)

// GetKongSystemSelfSignedCerts returns the self-signed certificate and key
// with CN=*.<controllerNamespace>.svc and subjectAltName=DNS:*.<controllerNamespace>.svc.
func GetKongSystemSelfSignedCerts() (cert []byte, key []byte) {
	_ = "STUB: not implemented"
	return nil, nil
}
