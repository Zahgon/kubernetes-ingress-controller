package manager

import (
	"context"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/go-logr/logr"
	"github.com/samber/mo"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/clients"
	ctrlref "github.com/kong/kubernetes-ingress-controller/v3/internal/controllers/reference"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane"
	dpconf "github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/config"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/sendconfig"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/konnect"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/license"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/metrics"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util/kubernetes/object/status"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// -----------------------------------------------------------------------------
// Controller Manager - Setup Utility Functions
// -----------------------------------------------------------------------------

func setupManagerOptions(ctx context.Context, logger logr.Logger, c *managercfg.Config, dbmode dpconf.DBMode) ctrl.Options {
	_ = "STUB: not implemented"
	return *new(ctrl.Options)
}

// configure the general manager options

// This is needed because controller-runtime keeps a global list of controller
// names and panics if there are duplicates.
// This is a workaround for that in tests.
// Ref: https://github.com/kubernetes-sigs/controller-runtime/pull/2902#issuecomment-2284194683

// This is checked in flags validation so this should never happen.

// If there are no configured watch namespaces, then we're watching ALL namespaces,
// and we don't have to bother individually caching any particular namespaces.
// This is the default behavior of the controller-runtime manager.
// If there are configured watch namespaces, then we're watching only those namespaces.

// In all other cases we are a multi-namespace setup and must watch all the
// c.WatchNamespaces.
// this mode does not set the Namespace option, so the manager will default to watching all namespaces
// MultiNamespacedCacheBuilder imposes a filter on top of that watch to retrieve scoped resources
// from the watched namespaces only.

// If ingress service has been provided the namespace for it should be
// watched so that controllers can see updates to the service.

func leaderElectionEnabled(logger logr.Logger, c managercfg.Config, dbmode dpconf.DBMode) bool {
	_ = "STUB: not implemented"
	return false
}

func setupDataplaneSynchronizer(
	logger logr.Logger,
	mgr manager.Manager,
	dataplaneClient dataplane.Client,
	proxySyncSeconds float32,
	initCacheSyncWait time.Duration,
) (*dataplane.Synchronizer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) setupAdmissionServer(
	ctx context.Context,
	referenceIndexers ctrlref.CacheIndexers,
	translatorFeatures translator.FeatureFlags,
	storer store.Storer,
) error {
	_ = "STUB: not implemented"
	return nil
}

// setupDataplaneAddressFinder returns a default and UDP address finder. These finders return the override addresses if
// set or the publish service addresses if no overrides are set. If no UDP overrides or UDP publish service are set,
// the UDP finder will also return the default addresses. If no override or publish service is set, this function
// returns nil finders and an error.
func setupDataplaneAddressFinder(mgrc client.Client, c managercfg.Config, log logr.Logger) (*dataplane.AddressFinder, *dataplane.AddressFinder, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func buildDataplaneAddressFinder(mgrc client.Client, publishStatusAddress []string, publishServiceNN mo.Option[k8stypes.NamespacedName]) (*dataplane.AddressFinder, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func generateAddressFinderGetter(mgrc client.Client, publishServiceNn k8stypes.NamespacedName) func(context.Context) ([]string, error) {
	_ = "STUB: not implemented"
	return nil
}

// adminAPIClients returns the kong clients given the config.
// When a list of URLs is provided via --kong-admin-url then those are used
// to create the list of clients.
// When a headless service name is provided via --kong-admin-svc then that is used
// to obtain a list of endpoints via EndpointSlice lookup in kubernetes API.
func adminAPIClients(
	ctx context.Context,
	c managercfg.Config,
	logger logr.Logger,
	discoverer *adminapi.Discoverer,
	factory adminapi.ClientFactory,
) ([]*adminapi.Client, error) {
	_ = "STUB: not implemented"
	// If kong-admin-svc flag has been specified then use it to get the list
	// of Kong Admin API endpoints.
	return nil, nil
}

// Otherwise fallback to the list of kong admin URLs.

type NoAvailableEndpointsError struct {
	serviceNN k8stypes.NamespacedName
}

func (e NoAvailableEndpointsError) Error() string { _ = "STUB: not implemented"; return "" }

type AdminAPIsDiscoverer interface {
	GetAdminAPIsForService(context.Context, client.Client, k8stypes.NamespacedName) (sets.Set[adminapi.DiscoveredAdminAPI], error)
}

type AdminAPIClientFactory interface {
	CreateAdminAPIClient(context.Context, adminapi.DiscoveredAdminAPI) (*adminapi.Client, error)
}

func AdminAPIClientFromServiceDiscovery(
	ctx context.Context,
	logger logr.Logger,
	kongAdminSvcNN k8stypes.NamespacedName,
	kubeClient client.Client,
	discoverer AdminAPIsDiscoverer,
	factory AdminAPIClientFactory,
	retryOpts ...retry.Option,
) ([]*adminapi.Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Retry this as we may encounter an error of getting 0 addresses,
// which can mean that Kong instances meant to be configured by this controller
// are not yet ready.
// If we end up in a situation where none of them are ready then bail
// because we have more code that relies on the configuration of Kong
// instance and without an address and there's no way to initialize the
// configuration validation and sending code.

// log the error if the error is NOT caused by 0 available gateway endpoints.

// setupLicenseGetter sets up a license getter to get Kong license from Konnect or `KongLicense` CRD.
// If synchoroniztion license from Konnect is enabled, it sets up and returns a Konnect license agent.
// If controller of `KongLicense` CRD is enabled and sync license with Konnect is disabled,
// it starts and returns a KongLicense controller.
func setupLicenseGetter(
	ctx context.Context,
	c managercfg.Config,
	setupLog logr.Logger,
	mgr manager.Manager,
	statusQueue *status.Queue,
) (license.Getter, error) {
	_ = "STUB: not implemented"
	// TODO https://github.com/Kong/kubernetes-ingress-controller/issues/3922
	// This requires the Konnect client, which currently requires c.Konnect.ConfigSynchronizationEnabled also.
	// We need to figure out exactly how that config surface works. Initial direction says add a separate toggle, but
	// we probably want to avoid that long term. If we do have separate toggles, we need an AND condition that sets up
	// the client and makes it available to all Konnect-related subsystems.
	return *new(license.Getter), nil
}

// Enable KongLicense controller if license synchornizition from Konnect is disabled.

// setupKonnectConfigSynchronizerWithMgr sets up Konnect config synchronizer and adds it to the manager runnables.
func setupKonnectConfigSynchronizerWithMgr(
	ctx context.Context,
	mgr manager.Manager,
	cfg managercfg.Config,
	kongConfig sendconfig.Config,
	updateStrategyResolver sendconfig.UpdateStrategyResolver,
	configStatusNotifier clients.ConfigStatusNotifier,
	metricsRecorder metrics.Recorder,
) (*konnect.ConfigSynchronizer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
