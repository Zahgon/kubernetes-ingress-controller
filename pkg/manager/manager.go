package manager

import (
	"context"
	"net/http"

	"github.com/go-logr/logr"
	"k8s.io/client-go/rest"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/clients"
	managerinternal "github.com/kong/kubernetes-ingress-controller/v3/internal/manager"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// Manager is an object representing an instance of the Kong Ingress Controller.
type Manager struct {
	id      ID
	cfg     managercfg.Config
	logger  logr.Logger
	manager *managerinternal.Manager
}

// NewManager creates a new instance of the Kong Ingress Controller. It does not start the controller.
func NewManager(ctx context.Context, id ID, logger logr.Logger, cfg managercfg.Config) (*Manager, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Run starts the Kong Ingress Controller. It blocks until the context is cancelled.
// It should be called only once per Manager instance.
func (m *Manager) Run(ctx context.Context) error {
	_ = "STUB: not implemented"
	// Enable anonymous reporting if enabled.
	return nil
}

// IsReady checks if the controller manager is ready to manage resources.
// It's only valid to call this method after the controller manager has been started
// with method Run(ctx).
func (m *Manager) IsReady() error { _ = "STUB: not implemented"; return nil }

// ID returns the unique identifier of the manager.
func (m *Manager) ID() ID {
	_ = "STUB: not implemented"

	// Config returns the configuration of the manager.
	return *new(ID)
}

func (m *Manager) Config() managercfg.Config {
	_ = "STUB: not implemented"

	// GetKubeconfig returns the Kubernetes REST config object associated with the instance.
	return *new(managercfg.Config)
}

func (m *Manager) GetKubeconfig() *rest.Config { _ = "STUB: not implemented"; return nil }

// GetClientsManager returns the clients manager associated with the instance.
func (m *Manager) GetClientsManager() *clients.AdminAPIClientsManager {
	_ = "STUB: not implemented"
	return nil
}

// DiagnosticsHandler returns the diagnostics handler of the manager if available. Otherwise, it returns nil.
func (m *Manager) DiagnosticsHandler() http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}
