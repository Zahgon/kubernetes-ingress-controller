package multiinstance

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/kong/kubernetes-ingress-controller/v3/pkg/manager"
)

const (
	// diagnosticsServerReadHeaderTimeout is the amount of time allowed to read request headers in the diagnostics server.
	diagnosticsServerReadHeaderTimeout = 5 * time.Second
)

// DiagnosticsServer is a server that provides diagnostics information for multiple instances managed by the manager.
// Each instance exposes its own diagnostics endpoints on `/{instanceID}/debug/config/` prefix. On every call to
// RegisterInstance or UnregisterInstance, the server rebuilds its mux to include the latest set of handlers.
type DiagnosticsServer struct {
	listenerPort int
	handlers     map[manager.ID]http.Handler
	pprofMux     *http.ServeMux

	muxLock sync.Mutex
	mux     *http.ServeMux
}

// DiagnosticsServerOption is a functional option for configuring the DiagnosticsServer.
type DiagnosticsServerOption func(*DiagnosticsServer)

func WithPprofHandler() DiagnosticsServerOption {
	_ = "STUB: not implemented"
	return *new(DiagnosticsServerOption)
}

func NewDiagnosticsServer(listenerPort int, opts ...DiagnosticsServerOption) *DiagnosticsServer {
	_ = "STUB: not implemented"
	return nil
}

// Start starts the diagnostics server.
func (s *DiagnosticsServer) Start(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// ServeHTTP serves the diagnostics server.
func (s *DiagnosticsServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

// RegisterInstance registers a new instance to the diagnostics server.
func (s *DiagnosticsServer) RegisterInstance(instanceID manager.ID, instanceDiagnosticsHandler http.Handler) {
	_ = "STUB: not implemented"
	return
}

// UnregisterInstance unregisters an instance from the diagnostics server.
func (s *DiagnosticsServer) UnregisterInstance(instanceID manager.ID) {
	_ = "STUB: not implemented"
	return
}

// rebuildMux rebuilds the mux with the current handlers. It should be called with the muxLock held.
func (s *DiagnosticsServer) rebuildMux() { _ = "STUB: not implemented"; return }

// It's possible an instance doesn't have a diagnostics handler. Handle that gracefully.
