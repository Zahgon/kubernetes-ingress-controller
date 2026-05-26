package helpers

import (
	"crypto/x509"
	"net/http"
	"net/url"
	"testing"
	"time"
)

type httpClientCfg struct {
	resolveHostTo      string
	rootCAs            *x509.CertPool
	insecureSkipVerify bool
}

// HTTPClientOption is a functional option for configuring the HTTP client.
type HTTPClientOption func(*httpClientCfg)

// WithResolveHostTo sets the host to resolve to (equivalent of `curl --resolve`).
func WithResolveHostTo(host string) HTTPClientOption {
	_ = "STUB: not implemented"
	return *new(HTTPClientOption)
}

// WithRootCAs sets the root CAs for the client.
func WithRootCAs(rootCAs *x509.CertPool) HTTPClientOption {
	_ = "STUB: not implemented"
	return *new(HTTPClientOption)
}

func WithInsecureSkipVerify() HTTPClientOption {
	_ = "STUB: not implemented"
	return *new(HTTPClientOption)
}

// DefaultHTTPClient returns a client that should be used by default in tests.
// All defaults that should be propagated to tests for use should be changed in here.
func DefaultHTTPClient(opts ...HTTPClientOption) *http.Client {
	_ = "STUB: not implemented"
	return nil
}

// It provides the equivalent of `curl --resolve` for the client.

// RetryableHTTPClient wraps a client with retry logic. That should be used when calling external services that might
// temporarily fail (e.g. Konnect APIs), and we don't want them to affect the test results.
func RetryableHTTPClient(base *http.Client) *http.Client { _ = "STUB: not implemented"; return nil }

// -----------------------------------------------------------------------------
// Testing Utility Functions - HTTP Requests
// -----------------------------------------------------------------------------

// MustHTTPRequest creates a request with provided parameters and it fails the
// test that it was called in when request creation fails.
func MustHTTPRequest(t *testing.T, method string, host, path string, headers map[string]string) *http.Request {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// Testing Utility Functions - Various HTTP related
// -----------------------------------------------------------------------------

type HTTPSOptions struct {
	InsecureSkipVerify bool
	CertPool           *x509.CertPool
}

// EventuallyGETPath makes a GET request to the Kong proxy multiple times until
// either the request starts to respond with the given status code and contents
// present in the response body, or until timeout occurs according to ingressWait
// time limits. This uses a "require" for the desired conditions so if this request
// doesn't eventually succeed the calling test will fail and stop.
// Parameter proxyURL is the URL of Kong Gateway proxy (set nil when it's not different
// from parameter host). Parameter host, path and headers are used to make the GET request.
// Parameter httpsOpts is used to set a cert pool for validating the server certificate
// or skipping the verification entirely (leave nil to use system one).
// Response is expected to have the given statusCode and contain the passed bodyContent.
func EventuallyGETPath(
	t *testing.T,
	proxyURL *url.URL,
	host string,
	path string,
	httpsOpts *HTTPSOptions,
	statusCode int,
	bodyContent string,
	requestHeaders map[string]string,
	waitDuration time.Duration,
	waitTick time.Duration,
	responseMatchers ...ResponseMatcher,
) {
	_ = "STUB: not implemented"
	return
}

// EventuallyExpectHTTP404WithNoRoute is used to check whether a given http response is (specifically) a Kong 404.
func EventuallyExpectHTTP404WithNoRoute(
	t *testing.T,
	proxyURL *url.URL,
	host string,
	path string,
	httpsOpts *HTTPSOptions,
	waitDuration time.Duration,
	waitTick time.Duration,
	headers map[string]string,
) {
	_ = "STUB: not implemented"
	return
}

// ResponseMatcher is a function that returns match-name and whether the response
// matches the provided criteria.
type ResponseMatcher func(resp *http.Response, respBody string) (key string, ok bool)

// MatchRespByStatusAndContent returns a responseMatcher that matches the given status code
// and body contents.
func MatchRespByStatusAndContent(
	responseName string,
	expectedStatusCode int,
	expectedBodyContents string,
) ResponseMatcher {
	_ = "STUB: not implemented"
	return *new(ResponseMatcher)
}

type CountHTTPResponsesConfig struct {
	Method      string
	Host        string
	Path        string
	Headers     map[string]string
	Duration    time.Duration
	RequestTick time.Duration
}

func CountHTTPGetResponses(
	t *testing.T,
	proxyURL *url.URL,
	cfg CountHTTPResponsesConfig,
	matchers ...ResponseMatcher,
) (matchedResponseCounter map[string]int) {
	_ = "STUB: not implemented"
	return nil
}

func countHTTPGetResponse(t *testing.T, req *http.Request, proxyURL *url.URL, matchCounter map[string]int, matchers ...ResponseMatcher) {
	_ = "STUB: not implemented"
	return
}

// DistributionOfMapValues returns a map of the values in the given counter map
// and the relative frequency of each value.
func DistributionOfMapValues(counter map[string]int) map[string]float64 {
	_ = "STUB: not implemented"
	return nil
}
