package tls

import (
	"crypto/tls"
)

// ExtractClientCertificates extracts tls.Certificates from TLSClientConfig.
// It returns nil in case there was no client cert and/or client key provided.
// In case of no certs specified, it returns nil, nil.
func ExtractClientCertificates(cert []byte, certFile string, key []byte, keyFile string) (*tls.Certificate, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// valueFromVariableOrFile uses v value if it's not empty, and falls back to reading a file content when value is missing.
// When both are empty, nil is returned.
func valueFromVariableOrFile(v []byte, file string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
