package health

import (
	"context"
	"net/http"

	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
)

// The file provides a standalone health check server instead of the server
// inside controller-runtime.manager because the manager is dependent on
// initial kong clients, but we want the liveness probe be OK if
// gateway discovery enabled, but 0 ready kong gateway endpoints detected.
// https://github.com/Kong/kubernetes-ingress-controller/issues/3592
// Furthermore, efforts to allow running controller code as a standalone instance
// require health/readiness examination via Go API instead of HTTP, so
// the server has to be decoupled from the manager.
// https://github.com/Kong/kubernetes-ingress-controller/issues/7044

// NewHealthCheckerFromFunc creates a new healthz.Checker from a function.
func NewHealthCheckerFromFunc(check func() error) healthz.Checker {
	_ = "STUB: not implemented"
	return *new(healthz.Checker)
}

// NewHealthCheckServer creates a new HealthCheckServer.
func NewHealthCheckServer(healthzCheck, readyzChecker healthz.Checker) *CheckServer {
	_ = "STUB: not implemented"
	return nil
}

// CheckServer provides health checks for
// liveness probe (/healthz) and readiness probe (/readyz).
type CheckServer struct {
	healthzCheck healthz.Checker
	readyzCheck  healthz.Checker
}

// ServeHTTP serves for liveness probe (/healthz) and readiness probe (/readyz).
func (s *CheckServer) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

// checker function not set or invalid path, return 404 not found

// check failed, return 500.

// check passed, return 200 OK

// Start starts the HTTP server serving healthz and readyz endpoints in a separate goroutine.
func (s *CheckServer) Start(ctx context.Context, addr string, logger logr.Logger) {
	_ = "STUB: not implemented"
	return
}

// We don't use the original context here as it's already done.
//nolint:contextcheck
