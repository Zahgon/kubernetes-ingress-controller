// Package manager implements the controller manager for all controllers
package manager

import (
	"context"
	"net/http"

	"github.com/go-logr/logr"
	"github.com/samber/mo"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/admission"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/clients"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/diagnostics"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/license"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// -----------------------------------------------------------------------------
// Controller Manager - Setup & Run
// -----------------------------------------------------------------------------

type InstanceID interface {
	String() string
}

type Manager struct {
	cfg                  managercfg.Config
	m                    manager.Manager
	synchronizer         *dataplane.Synchronizer
	diagnosticsServer    mo.Option[diagnostics.Server]
	diagnosticsCollector mo.Option[*diagnostics.Collector]
	diagnosticsHandler   mo.Option[*diagnostics.HTTPHandler]
	admissionServer      mo.Option[*admission.Server]
	kubeconfig           *rest.Config
	clientsManager       *clients.AdminAPIClientsManager
	licenseGetter        mo.Option[license.Getter]
}

// New configures the controller manager call Start.
func New(
	ctx context.Context,
	instanceID InstanceID,
	c managercfg.Config,
	logger logr.Logger,
) (*Manager, error) {
	_ = "STUB: not implemented"
	// Inject logger into the context so it can be used by the controllers and other components without
	// passing it explicitly when they accept a context.
	return nil, nil
}

// Ensure that instance of config is valid, otherwise don't start the manager.

// Get Kong configuration root(s) to validate them and extract Kong's version.

// Create an empty record.FakeRecorder with no Events channel to discard all events.

// BUG: kubebuilder (at the time of writing - 3.0.0-rc.1) does not allow this tag anywhere else than main.go
// See https://github.com/kubernetes-sigs/kubebuilder/issues/932
// +kubebuilder:scaffold:builder

// In case of failures when building Konnect related objects, we're not returning errors as Konnect is not
// considered critical feature, and it should not break the basic functionality of the controller.

// Set up a config status notifier to be used by Konnect related components. Register it with the data plane
// client so it can send status updates to Konnect.

// Setup Konnect ConfigSynchronizer with manager.

// Setup Konnect NodeAgent with manager.

// Setup and inject license getter.

// waitForKubernetesAPIReadiness waits for the Kubernetes API to be ready. It's used as a prerequisite to run any
// controller components (i.e. Manager along with its Runnables).
// It retries with a timeout of 1m and a fixed delay of 1s.
func waitForKubernetesAPIReadiness(ctx context.Context, logger logr.Logger, mgr manager.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

// Call the readiness check of the Kubernetes API server: https://kubernetes.io/docs/reference/using-api/health-checks/.

// We're waiting for the readiness check to return status 200.

// We're using a context with timeout, so we don't need to limit the number of attempts.

// setupKonnectNodeAgentWithMgr creates and adds Konnect NodeAgent as the manager's Runnable.
func setupKonnectNodeAgentWithMgr(
	c managercfg.Config,
	mgr manager.Manager,
	configStatusSubscriber clients.ConfigStatusSubscriber,
	clientsManager *clients.AdminAPIClientsManager,
	logger logr.Logger,
	instanceID InstanceID,
) error {
	_ = "STUB: not implemented"
	return nil
}

// resolveControllerHostnameForKonnect resolves the hostname to be used by Konnect NodeAgent. It tries to get the pod
// name and namespace, and if it fails, it falls back to using the hostname. If that fails too, it generates a random
// UUID.
func resolveControllerHostnameForKonnect(logger logr.Logger) string {
	_ = "STUB: not implemented"
	return ""
}

// setupDiagnostics creates diagnostics components (collector, server) if enabled in the configuration and prepares
// them to be run by the manager. It returns a non-empty diagnostics.Provider if config dumps are enabled.
func (m *Manager) setupDiagnostics(
	ctx context.Context,
	c managercfg.Config,
) mo.Option[diagnostics.Client] {
	_ = "STUB: not implemented"
	return nil
}

// If neither profiling nor config dumps are enabled, we don't need to setup diagnostics at all.

// If config dumps are enabled, we need to create a diagnostics collector, setup an HTTP handler exposing its
// diagnostics, and pass it to the server options so it's plugged in.

// If diagnosticsCollector is set, it means that config dumps are enabled and we should return a diagnostics.Client.

// Run starts the Kong Ingress Controller. It blocks until the context is cancelled.
// It should be called only once per Manager instance.
func (m *Manager) Run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// IsReady checks if the controller manager is ready to manage resources.
// It's only valid to call this method after the controller manager has been started
// with method Run(ctx).
func (m *Manager) IsReady() error {
	_ = "STUB: not implemented"

	// If we're elected as leader then report readiness based on the readiness
	// of dataplane synchronizer.
	return nil
}

// Do not mark the pod ready if KIC is configured to synchronize license from Konnect but no license can be found.

// If we're not the leader then just report as ready.

// DiagnosticsHandler returns the diagnostics HTTP handler if it's enabled in the configuration. Otherwise, it returns nil.
func (m *Manager) DiagnosticsHandler() http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

// GetKubeconfig returns the Kubernetes client configuration used by the manager.
func (m *Manager) GetKubeconfig() *rest.Config { _ = "STUB: not implemented"; return nil }

// GetClientsManager returns the AdminAPIClientsManager used by the manager.
// TODO: It is used by telemetry to calculate kongVersion, DB mode and router
// flavor. It shouldn't be exposed so wide, only relevant stuff.
func (m *Manager) GetClientsManager() *clients.AdminAPIClientsManager {
	_ = "STUB: not implemented"
	return nil
}
