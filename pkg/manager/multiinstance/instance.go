package multiinstance

import (
	"context"
	"net/http"
	"sync"

	"github.com/go-logr/logr"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// instance represents a single manager.Manager instance in the multi-instance manager.
type instance struct {
	logger  logr.Logger
	in      ManagerInstance
	cfgHash string

	stopOnce sync.Once
	stopCh   chan struct{}
}

func newInstance(in ManagerInstance, logger logr.Logger) (*instance, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Stop stops the instance. Only its first call has an effect.
func (i *instance) Stop() {
	_ = "STUB: not implemented"
	// Close stopCh only once as otherwise it would panic.
	return
}

// StopChannel returns a channel one can use to wait for the instance to stop.
func (i *instance) StopChannel() <-chan struct{} {
	_ = "STUB: not implemented"

	// Config returns the configuration of the instance.
	return nil
}

func (i *instance) Config() managercfg.Config {
	_ = "STUB: not implemented"
	return *

	// ConfigHash returns a hash of the instance's configuration.
	new(managercfg.Config)
}

func (i *instance) ConfigHash() string {
	_ = "STUB: not implemented"

	// Run runs the instance in a goroutine and blocks until the instance is stopped or the context is done.
	return ""
}

func (i *instance) Run(ctx context.Context) { _ = "STUB: not implemented"; return }

// Cancel the context once the parent context is done or the instance is stopped.

// DiagnosticsHandler returns an HTTP handler that exposes diagnostics information for this instance. It can return
// nil if the instance does not expose diagnostics information.
func (i *instance) DiagnosticsHandler() http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

// IsReady returns an error if the instance is not ready.
func (i *instance) IsReady() error { _ = "STUB: not implemented"; return nil }
