package test

import (
	"crypto/x509"
)

type Protocol string

const (
	ProtocolTCP Protocol = "tcp"
	ProtocolUDP Protocol = "udp"
	ProtocolTLS Protocol = "tls"
)

type TLSOpt struct {
	CertPool    *x509.CertPool
	Hostname    string
	Passthrough bool
}

// WithTLSOption returns a tlsOpt struct with the provided values. Use it when ProtocolTLS is used.
// If passthrough is true, the go-echo service should return a message mentioning that it is listening
// in TLS mode.
func WithTLSOption(hostname string, certPool *x509.CertPool, passthrough bool) TLSOpt {
	_ = "STUB: not implemented"
	return *new(TLSOpt)
}

// EchoResponds takes a TCP, TLS or UDP address URL and a Pod name and checks if
// a go-echo instance is running on that Pod at that address. For TLS tlsOpt is
// required, otherwise it panics.
// It sends a message and checks if returned one matches. It returns an error with
// an explanation, wraps typical errors as io.EOF or syscall.ECONNRESET.
func EchoResponds(protocol Protocol, url string, podName string, tlsOpt ...TLSOpt) error {
	_ = "STUB: not implemented"
	return nil
}

// If we are testing with passthrough, the go-echo service should return a message
// mentioning that it is listening in TLS mode.

// add 1 for newline
