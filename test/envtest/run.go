package envtest

import (
	"context"
	"testing"
	"time"

	"k8s.io/client-go/rest"

	"github.com/kong/kubernetes-ingress-controller/v3/pkg/manager"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
	"github.com/kong/kubernetes-ingress-controller/v3/test/mocks"
)

const (
	// PublishServiceName is the name of the publish service used in Gateway API tests.
	PublishServiceName = "publish-svc"

	// ManagerStartupWaitTime is the time to wait for the manager to start.
	ManagerStartupWaitTime = 5 * time.Second

	// ManagerStartupWaitInterval is the interval to wait for the manager to start.
	ManagerStartupWaitInterval = time.Millisecond
)

// WithDefaultEnvTestsConfig modifies a managercfg.Config for use in envtests.
func WithDefaultEnvTestsConfig(envcfg *rest.Config) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

// Override the APIServer.

// Shorten the wait in tests.

// And other settings which are irrelevant here.

// Set the GracefulShutdownTimeout to 0 to prevent errors:
// failed waiting for all runnables to end within grace period of 30s: context deadline exceeded
// Ref: https://github.com/kubernetes-sigs/controller-runtime/blob/e59161ee/pkg/manager/internal.go#L543-L548

// Disable Gateway API controllers, enable those only in tests that use them.

// Disable leader election, which doesn't work outside the cluster and is irrelevant for single-instance tests.

func WithGatewayFeatureEnabled(cfg *managercfg.Config) { _ = "STUB: not implemented"; return }

func WithGatewayAPIControllers() func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithGatewayToReconcile(gatewayNN string) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithPublishService(namespace string) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithPublishStatusAddress(addresses []string, udps []string) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithIngressClass(name string) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithProxySyncSeconds(period float32) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithDiagnosticsServer(port int) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithDiagnosticsWithoutServer() func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithHealthProbePort(port int) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithProfiling() func(cfg *managercfg.Config) { _ = "STUB: not implemented"; return nil }

func WithUpdateStatus() func(cfg *managercfg.Config) { _ = "STUB: not implemented"; return nil }

func WithKongServiceFacadeFeatureEnabled() func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithKongUpstreamPolicyEnabled() func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithKongAdminURLs(urls ...string) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithAdmissionWebhookEnabled(key, cert []byte, port int) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithMetricsAddr(addr string) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithTelemetry(splunkEndpoint string, telemetryPeriod time.Duration) managercfg.Opt {
	_ = "STUB: not implemented"
	return *new(managercfg.Opt)
}

func WithCacheSyncTimeout(d time.Duration) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithFeatureGate(name string, enabled bool) func(cfg *managercfg.Config) {
	_ = "STUB: not implemented"
	return nil
}

// AdminAPIOptFns wraps a variadic list of mocks.AdminAPIHandlerOpt and returns
// a slice containing all of them.
// The purpose of this is func is to make the call sites a bit less verbose.
//
// NOTE: Ideally we'd refactor the RunManager() so that it'd not need to accept
// an empty slice of mocks.AdminAPIHandlerOpt or a call to AdminAPIOptFns() with
// no arguments but we can't accept 2 variadic list parameters.
// A slight refactor might be beneficial here.
func AdminAPIOptFns(fns ...mocks.AdminAPIHandlerOpt) []mocks.AdminAPIHandlerOpt {
	_ = "STUB: not implemented"
	return nil
}

func SetupManager(
	ctx context.Context,
	t *testing.T,
	mgrID manager.ID,
	envcfg *rest.Config,
	adminAPIOpts []mocks.AdminAPIHandlerOpt,
	modifyCfgFns ...managercfg.Opt,
) *manager.Manager {
	_ = "STUB: not implemented"
	return nil
}

// Add the user-provided modifyCfgFns last so they can override the defaults.

// RunManager runs the manager in a goroutine. It's possible to modify the manager's configuration
// by passing in modifyCfgFns. The manager is stopped when the context is canceled.
func RunManager(
	ctx context.Context,
	t *testing.T,
	envcfg *rest.Config,
	adminAPIOpts []mocks.AdminAPIHandlerOpt,
	modifyCfgFns ...managercfg.Opt,
) LogsObserver {
	_ = "STUB: not implemented"
	return *new(LogsObserver)
}

// This wait group makes it so that we wait for manager to exit.
// This way we get clean test logs not mixing between tests.

// WaitForManagerStart waits for the manager to start. The indication of the manager starting is
// the "Starting manager" log entry that is emitted just before the manager starts.
// Note: We cannot rely here on the manager's readiness probe because it returns 200 OK as soon as it
// starts listening which happens before the manager actually starts.
func WaitForManagerStart(t *testing.T, logsObserver LogsObserver) {
	_ = "STUB: not implemented"
	return
}
