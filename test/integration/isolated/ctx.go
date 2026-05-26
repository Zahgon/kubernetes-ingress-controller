//go:build integration_tests

package isolated

import (
	"context"
	"crypto/x509"
	"net/url"
	"testing"

	"github.com/kong/kubernetes-testing-framework/pkg/clusters"
)

// SetInCtxForT sets a value in the context that can be later retrieved with GetFromCtxForT.
// It has 1 type parameter which is the type of the value to set in context.
//
// Due to the usage of type parameter this allows to get only 1 value from the context.
// If users want to be able to store more than 1 value of the same type then they
// should use e.g. a slice or a struct containing those.
func SetInCtxForT[R any](ctx context.Context, t *testing.T, r R) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetFromCtxForT gets a value from the context that was previously set with SetInCtxForT.
// It has 1 type parameter which is the type of the value to get.
// It will fail the test if the value is not found or if the type does not match.
//
// Due to the usage of type parameter this allows to get only 1 value from the context.
// If users want to be able to store more than 1 value of the same type then they
// should use e.g. a slice or a struct containing those.
func GetFromCtxForT[R any](ctx context.Context, t *testing.T) R {
	_ = "STUB: not implemented"
	return *new(R)
}

type ctxKey[R any] string

func getCtxKey[R any](t *testing.T) ctxKey[R] {
	_ = "STUB: not implemented"

	// When we pass t.Name() from inside an `assess` step, the name is in the form TestName/Features/Assess.
	return nil
}

// When we pass t.Name() from inside a `testenv.BeforeEachTest` function, the name is just TestName.

func setInCtx[KeyT comparable, R any](ctx context.Context, key KeyT, r R) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

type _cluster struct{}

// SetClusterInCtx sets the cluster in the context.
func SetClusterInCtx(ctx context.Context, c clusters.Cluster) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetClusterFromCtx gets the cluster from the context.
func GetClusterFromCtx(ctx context.Context) clusters.Cluster {
	_ = "STUB: not implemented"
	return *new(clusters.Cluster)
}

type _runID struct{}

// SetRunIDInCtx sets the runID in the context.
func SetRunIDInCtx(ctx context.Context, runID string) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetRunIDFromCtx gets the runID from the context.
func GetRunIDFromCtx(ctx context.Context) string { _ = "STUB: not implemented"; return "" }

type _udpURL struct{}

// SetUDPURLInCtx sets the UDP URL in the context.
func SetUDPURLInCtx(ctx context.Context, url string) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetUDPURLFromCtx gets the UDP URL from the context.
func GetUDPURLFromCtx(ctx context.Context) string { _ = "STUB: not implemented"; return "" }

type _tlsURL struct{}

// SetTLSURLInCtx sets the TLS URL in the context.
func SetTLSURLInCtx(ctx context.Context, url string) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetTLSURLFromCtx gets the TLS URL from the context.
func GetTLSURLFromCtx(ctx context.Context) string { _ = "STUB: not implemented"; return "" }

type _tcpURL struct{}

// SetTCPURLInCtx sets the TCP URL in the context.
func SetTCPURLInCtx(ctx context.Context, url string) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetTCPURLFromCtx gets the TCP URL from the context.
func GetTCPURLFromCtx(ctx context.Context) string { _ = "STUB: not implemented"; return "" }

type _proxyHTTPURL struct{}

// SetHTTPURLInCtx sets the proxy URL in the context.
func SetHTTPURLInCtx(ctx context.Context, url *url.URL) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetHTTPURLFromCtx gets the proxy URL from the context.
func GetHTTPURLFromCtx(ctx context.Context) *url.URL { _ = "STUB: not implemented"; return nil }

type _proxyHTTPSURL struct{}

// SetHTTPSURLInCtx sets the proxy URL in the context.
func SetHTTPSURLInCtx(ctx context.Context, url *url.URL) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetHTTPSURLFromCtx gets the proxy URL from the context.
func GetHTTPSURLFromCtx(ctx context.Context) *url.URL { _ = "STUB: not implemented"; return nil }

type _adminURL struct{}

// SetAdminURLInCtx sets the admin URL in the context.
func SetAdminURLInCtx(ctx context.Context, url *url.URL) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetAdminURLFromCtx gets the admin URL from the context.
func GetAdminURLFromCtx(ctx context.Context) *url.URL { _ = "STUB: not implemented"; return nil }

type _diagURL struct{}

// SetDiagURLInCtx sets the diag URL in the context.
func SetDiagURLInCtx(ctx context.Context, url *url.URL) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetDiagURLFromCtx gets the diag URL from the context.
func GetDiagURLFromCtx(ctx context.Context) *url.URL { _ = "STUB: not implemented"; return nil }

type _ingressClass struct{}

// GetIngressClassFromCtx gets the Ingress Class from the context.
func GetIngressClassFromCtx(ctx context.Context) string { _ = "STUB: not implemented"; return "" }

type _certPool struct{}

// SetCertPoolInCtx sets the cert pool in the context.
func SetCertPoolInCtx(ctx context.Context, certPool *x509.CertPool) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetCertPoolFromCtx gets the cert pool from the context.
func GetCertPoolFromCtx(ctx context.Context) *x509.CertPool { _ = "STUB: not implemented"; return nil }
