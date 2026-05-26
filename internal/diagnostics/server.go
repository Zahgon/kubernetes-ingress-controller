package diagnostics

import (
	"context"
	"net/http"
	"time"

	"github.com/go-logr/logr"
)

const (
	defaultHTTPReadHeaderTimeout = 10 * time.Second
)

// Server is an HTTP server running exposing the pprof profiling tool, and processing diagnostic dumps of Kong configurations.
type Server struct {
	logger                   logr.Logger
	cfg                      ServerConfig
	configDiagnosticsHandler http.Handler
}

// ServerConfig contains configuration for the diagnostics server.
type ServerConfig struct {
	// ProfilingEnabled enables Golang profiling endpoints under /debug/pprof/ prefix.
	ProfilingEnabled bool

	// DumpSensitiveConfig makes config dumps to include sensitive information.
	DumpSensitiveConfig bool

	// ListenerPort is the port the diagnostics server will listen on.
	ListenerPort int
}

// ServerOption is a functional option for configuring the server.
type ServerOption func(*Server)

// WithConfigDiagnostics enables the config diagnostics handler (with /debug/config/ prefix).
func WithConfigDiagnostics(handler http.Handler) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// NewServer creates a diagnostics server. Listen() must be called to start the server.
func NewServer(logger logr.Logger, cfg ServerConfig, opts ...ServerOption) Server {
	_ = "STUB: not implemented"
	return *new(Server)
}

// Listen starts up the HTTP server and blocks until ctx expires.
func (s *Server) Listen(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

//nolint:contextcheck

// installProfilingHandlers adds the Profiling webservice to the given mux.
func profilingHandler() *http.ServeMux { _ = "STUB: not implemented"; return nil }
