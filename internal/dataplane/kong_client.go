package dataplane

import (
	"context"
	"sync"
	"time"

	"github.com/go-logr/logr"
	"github.com/kong/go-database-reconciler/pkg/file"
	"github.com/kong/go-kong/kong"
	"github.com/samber/mo"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/clients"
	dpconf "github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/config"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/configfetcher"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/deckgen"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/failures"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/fallback"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/sendconfig"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/diagnostics"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/metrics"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
	k8sobj "github.com/kong/kubernetes-ingress-controller/v3/internal/util/kubernetes/object"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util/kubernetes/object/status"
)

const (
	// KongConfigurationApplySucceededEventReason defines an event reason to tell the updating of Kong configuration succeeded.
	KongConfigurationApplySucceededEventReason = "KongConfigurationSucceeded"
	// KongConfigurationTranslationFailedEventReason defines an event reason used for creating all translation resource failure events.
	KongConfigurationTranslationFailedEventReason = "KongConfigurationTranslationFailed"
	// KongConfigurationApplyFailedEventReason defines an event reason used for creating all config apply resource failure events.
	KongConfigurationApplyFailedEventReason = "KongConfigurationApplyFailed"

	// FallbackKongConfigurationApplySucceededEventReason defines an event reason to tell the updating of fallback Kong configuration succeeded.
	FallbackKongConfigurationApplySucceededEventReason = "FallbackKongConfigurationSucceeded"
	// FallbackKongConfigurationTranslationFailedEventReason defines an event reason used for creating fallback translation resource failure events.
	FallbackKongConfigurationTranslationFailedEventReason = "FallbackKongConfigurationTranslationFailed"
	// FallbackKongConfigurationApplyFailedEventReason defines an event reason used for creating fallback config apply resource failure events.
	FallbackKongConfigurationApplyFailedEventReason = "FallbackKongConfigurationApplyFailed"
)

// NoReadyGatewayClientsError is the type of the error returned when no available gateway clients are discovered.
type NoReadyGatewayClientsError struct{}

// Error method implements the error interface.
func (e NoReadyGatewayClientsError) Error() string { _ = "STUB: not implemented"; return "" }

// -----------------------------------------------------------------------------
// Dataplane Client - Kong - Public Types
// -----------------------------------------------------------------------------

// KongConfigBuilder builds a Kong configuration from a Kubernetes object cache.
type KongConfigBuilder interface {
	BuildKongConfig() translator.KongConfigBuildingResult
	UpdateCache(store.CacheStores)
	CustomEntityTypes() []string
}

// FallbackConfigGenerator generates a fallback configuration based on a cache snapshot and a set of broken objects.
type FallbackConfigGenerator interface {
	GenerateExcludingBrokenObjects(
		store.CacheStores,
		[]fallback.ObjectHash,
	) (store.CacheStores, fallback.GeneratedCacheMetadata, error)
	GenerateBackfillingBrokenObjects(
		currentCache store.CacheStores,
		lastValidCache *store.CacheStores,
		brokenObjects []fallback.ObjectHash,
	) (store.CacheStores, fallback.GeneratedCacheMetadata, error)
}

// KonnectKongStateUpdater is an interface for updating the current state of configuration seen by Konnect.
type KonnectKongStateUpdater interface {
	UpdateKongState(kongState *kongstate.KongState, isFallback bool)
}

// KongClient is a threadsafe high level API client for the Kong data-plane(s)
// which parses Kubernetes object caches into Kong Admin configurations and
// sends them as updates to the data-plane(s) (Kong Admin API).
type KongClient struct {
	logger logr.Logger

	// requestTimeout is the maximum amount of time that should be waited for
	// requests to the data-plane to receive a response.
	requestTimeout time.Duration

	// cache is the Kubernetes object cache which is used to list Kubernetes
	// objects for parsing into Kong objects.
	cache *store.CacheStores

	// kongConfig is the client configuration for the Kong Admin API
	kongConfig sendconfig.Config

	// dbmode indicates the current database mode of the backend Kong Admin API
	dbmode dpconf.DBMode

	// lock is used to ensure threadsafety of the KongClient object
	lock sync.RWMutex

	// diagnostic is the client and configuration for reporting diagnostic
	// information during data-plane update runtime.
	diagnostic diagnostics.Client

	// metricsRecorder is the client for shipping metrics information
	// updates to the prometheus exporter.
	metricsRecorder metrics.Recorder

	// kubernetesObjectReportLock is a mutex for thread-safety of
	// kubernetes object reporting functionality.
	kubernetesObjectReportLock sync.RWMutex

	// kubernetesObjectStatusQueue is a queue that needs to be messaged whenever
	// a Kubernetes object has had configuration for itself successfully applied
	// to the data-plane: messages will trigger reconciliation in the control plane
	// so that status for the objects can be updated accordingly. This is only in
	// use when kubernetesObjectReportsEnabled is true.
	kubernetesObjectStatusQueue *status.Queue

	// kubernetesObjectReportsEnabled indicates whether the data-plane client will
	// file reports about Kubernetes objects which are successfully configured for
	// in the data-plane
	kubernetesObjectReportsEnabled bool

	// kubernetesObjectReportsFilter is a set of objects which were included
	// in the most recent Update(). This can be helpful for callers to determine
	// whether a Kubernetes object has corresponding data-plane configuration that
	// is actively configured (e.g. to know how to set the object status).
	kubernetesObjectReportsFilter k8sobj.ConfigurationStatusSet

	// eventRecorder is used to record warning events for resource failures.
	eventRecorder record.EventRecorder

	// SHAs is a slice is configuration hashes send in last batch send.
	SHAs []string

	// clientsProvider allows retrieving the most recent set of clients.
	clientsProvider clients.AdminAPIClientsProvider

	// configStatusNotifier notifies status of configuring kong gateway.
	configStatusNotifier clients.ConfigStatusNotifier

	// updateStrategyResolver resolves the update strategy for a given Kong Gateway.
	updateStrategyResolver sendconfig.UpdateStrategyResolver

	// configChangeDetector detects changes in the configuration.
	configChangeDetector sendconfig.ConfigurationChangeDetector

	// kongConfigBuilder is used to translate Kubernetes objects into Kong configuration.
	kongConfigBuilder KongConfigBuilder

	// kongConfigFetcher fetches the loaded configuration and status from a Kong node.
	kongConfigFetcher configfetcher.LastValidConfigFetcher

	// controllerPodReference is a reference to the controller pod this client is running in.
	// It may be empty if the client is not running in a pod (e.g. in a unit test).
	controllerPodReference mo.Option[k8stypes.NamespacedName]

	// fallbackConfigGenerator is used to generate a fallback configuration in case of sync failures.
	fallbackConfigGenerator FallbackConfigGenerator

	// lastProcessedSnapshotHash stores the hash of the last processed Kubernetes objects cache snapshot. It's used to determine configuration
	// changes. Please note it is always empty when the `FallbackConfiguration` feature gate is turned off.
	lastProcessedSnapshotHash store.SnapshotHash

	// lastValidCacheSnapshot stores the state of the cache that was last successfully synced with the gateways.
	// Please note it is only populated when the `FallbackConfiguration` feature gate is turned on and the
	// `--use-last-valid-config-for-fallback` flag is set.
	// lastValidCacheSnapshot and lastProcessedSnapshotHash do not always keep values related to the same cache snapshot.
	// While lastProcessedSnapshotHash keeps track of the last processed cache snapshot (the one kept in KongClient.cache),
	// lastValidCacheSnapshot can also represent the fallback cache snapshot that was successfully synced with gateways.
	lastValidCacheSnapshot *store.CacheStores

	// konnectKongStateUpdater is used to update the current state seen by Konnect that will be picked asynchronously
	// by the Konnect config synchronization loop.
	konnectKongStateUpdater KonnectKongStateUpdater
}

// KongClientOption is a functional option for configuring a KongClient.
type KongClientOption func(*KongClient)

// WithDiagnosticsClient sets the diagnostic client for the KongClient.
func WithDiagnosticsClient(diagnostic diagnostics.Client) func(*KongClient) {
	_ = "STUB: not implemented"
	return nil
}

// NewKongClient provides a new KongClient object after connecting to the
// data-plane API and verifying integrity.
func NewKongClient(
	logger logr.Logger,
	timeout time.Duration,
	kongConfig sendconfig.Config,
	eventRecorder record.EventRecorder,
	dbMode dpconf.DBMode,
	clientsProvider clients.AdminAPIClientsProvider,
	updateStrategyResolver sendconfig.UpdateStrategyResolver,
	configChangeDetector sendconfig.ConfigurationChangeDetector,
	kongConfigFetcher configfetcher.LastValidConfigFetcher,
	kongConfigBuilder KongConfigBuilder,
	cacheStores *store.CacheStores,
	fallbackConfigGenerator FallbackConfigGenerator,
	metricsRecorder metrics.Recorder,
	opts ...KongClientOption,
) (*KongClient, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *KongClient) initializeControllerPodReference() { _ = "STUB: not implemented"; return }

// -----------------------------------------------------------------------------
// Dataplane Client - Kong - Public Methods
// -----------------------------------------------------------------------------

// UpdateObject accepts a Kubernetes controller-runtime client.Object and adds/updates that to the configuration cache.
// It will be asynchronously converted into the upstream Kong DSL and applied to the Kong Admin API.
// A status will later be added to the object whether the configuration update succeeds or fails.
func (c *KongClient) UpdateObject(obj client.Object) error {
	_ = "STUB: not implemented"
	// we do a deep copy of the object here so that the caller can continue to use
	// the original object in a threadsafe manner.
	return nil
}

// DeleteObject accepts a Kubernetes controller-runtime client.Object and removes it from the configuration cache.
// The delete action will asynchronously be converted to Kong DSL and applied to the Kong Admin API.
// A status will later be added to the object whether the configuration update succeeds or fails.
//
// under the hood the cache implementation will ignore deletions on objects
// that are not present in the cache, so in those cases this is a no-op.
func (c *KongClient) DeleteObject(obj client.Object) error { _ = "STUB: not implemented"; return nil }

// ObjectExists indicates whether or not any version of the provided object is already present in the proxy.
func (c *KongClient) ObjectExists(obj client.Object) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// allEqual returns true if all provided objects are equal.
func allEqual[T any](objs ...T) bool { _ = "STUB: not implemented"; return false }

// Listeners retrieves the currently configured listeners from the underlying
// proxy so that callers can gather this metadata to know which ports
// and protocols are in use by the proxy.
func (c *KongClient) Listeners(ctx context.Context) ([]kong.ProxyListener, []kong.StreamListener, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// This lock here (which is shared with .Update()) prevents a data race
// between reading the client(s) and setting the last applied SHA via client's
// SetLastConfigSHA() method. It's not ideal but it should do for now.

// If there are no ready clients yet, we should return an error of certain type to imply it.

// -----------------------------------------------------------------------------
// Dataplane Client - Kong - Reporting
// -----------------------------------------------------------------------------

// EnableKubernetesObjectReports turns on reporting for Kubernetes objects which are
// configured as part of Update() operations. Enabling this makes it possible to use
// ObjectConfigured(obj) to determine whether an object has successfully been
// configured for on the data-plane.
func (c *KongClient) EnableKubernetesObjectReports(q *status.Queue) {
	_ = "STUB: not implemented"
	return
}

// AreKubernetesObjectReportsEnabled returns true or false whether this client has been
// configured to report on Kubernetes objects which have been successfully
// configured for in the data-plane.
func (c *KongClient) AreKubernetesObjectReportsEnabled() bool {
	_ = "STUB: not implemented"
	return false
}

// KubernetesObjectIsConfigured reports whether the provided object has active
// configuration for itself successfully applied to the data-plane.
func (c *KongClient) KubernetesObjectIsConfigured(obj client.Object) bool {
	_ = "STUB: not implemented"
	return false
}

// KubernetesObjectConfigurationStatus reports the status of applying provided object's
// configuration to the data-plane.
func (c *KongClient) KubernetesObjectConfigurationStatus(obj client.Object) k8sobj.ConfigurationStatus {
	_ = "STUB: not implemented"
	return *new(k8sobj.ConfigurationStatus)
}

// -----------------------------------------------------------------------------
// Dataplane Client - Kong - Interface Implementation
// -----------------------------------------------------------------------------

// DBMode indicates which database the Kong Gateway is using.
func (c *KongClient) DBMode() dpconf.DBMode { _ = "STUB: not implemented"; return *new(dpconf.DBMode) }

// Update parses the Cache present in the client and converts current
// Kubernetes state into Kong objects and state, and then ships the
// resulting configuration to the data-plane (Kong Admin API).
func (c *KongClient) Update(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// If Kong is running in dbless mode, we can fetch and store the last good configuration.

// Fetch the last valid configuration from the proxy only in case there is no valid
// configuration already stored in memory. This can happen when KIC restarts and there
// already is a Kong Proxy with a valid configuration loaded.

// If the client fails to fetch the last good configuration, we log it
// and carry on, as this is a condition that can be recovered with the following steps.

// If FallbackConfiguration is enabled, we take a snapshot of the cache so that we operate on a consistent
// set of resources in case of failures being returned from Kong. As we're going to generate a fallback config
// based on the cache contents, we need to ensure it is not modified during the process.

// Empty snapshot hash means that the cache hasn't changed since the last snapshot was taken. That optimization can be used
// in main code path to avoid unnecessary processing. TODO: https://github.com/Kong/kubernetes-ingress-controller/issues/6095

// Taking into account the results of syncing configuration with Gateways and potential translation
// failures, calculate the config status and update it.

// In case of a failure in syncing configuration with Gateways, propagate the error.

// Update result is positive only if gateways were successfully synced with the current config, so we still
// need to return the error here even if we succeeded recovering.

// Send configuration to Konnect only when successfully applied configuration to Kong Gateways run in cluster.

// Gateways were successfully synced with the current configuration, so we can update the last valid cache snapshot.

// report on configured Kubernetes objects if enabled

// if the configuration SHAs that have just been pushed are different than
// what's been previously pushed.

// maybePreserveTheLastValidConfigCache preserves the last valid configuration cache if the `FallbackConfiguration`
// feature gate is enabled and the `--enable-last-valid-config-fallback` flag is set.
func (c *KongClient) maybePreserveTheLastValidConfigCache(lastValidCache store.CacheStores) {
	_ = "STUB: not implemented"
	return
}

// maybeTryRecoveringFromGatewaysSyncError tries to recover from a configuration rejection if the error is of the expected
// UpdateError type. Otherwise, we assume the error is non-recoverable by means of fallback configuration generation
// or applying the last valid configuration, and we need to rely on the retry mechanism. It can happen in case of
// transient network issues, internal server errors, etc.
//
// The recovery can be handled in two ways:
// 1. Generating a fallback configuration and pushing it to the gateways if FallbackConfiguration feature is enabled and
// the UpdateError contains at least 1 broken object.
// 2. Applying the last valid configuration to the gateways if FallbackConfiguration is disabled, fallback
// configuration generation fails, or the UpdateError does not contain any broken objects (it can happen if a gateway
// returns 400 with no meaningful entities' errors).
func (c *KongClient) maybeTryRecoveringFromGatewaysSyncError(
	ctx context.Context,
	cacheSnapshot store.CacheStores,
	gatewaysSyncErr error,
) error {
	_ = "STUB: not implemented"
	// If the error is not of the expected UpdateError type, we should log it and skip the recovery.
	return nil
}

// If configuration was rejected by the gateways, we identified at least one broken object and FallbackConfiguration
// is enabled, we should generate a fallback configuration and push it to the gateways.

// If we failed to recover using the fallback configuration, we should log the error and carry on with the last
// valid configuration.

// If FallbackConfiguration is disabled, we skipped or failed to recover using the fallback configuration, we should
// apply the last valid configuration to the gateways.

// tryRecoveringWithFallbackConfiguration tries to recover from a configuration rejection by generating a fallback
// configuration excluding affected objects from the cache.
func (c *KongClient) tryRecoveringWithFallbackConfiguration(
	ctx context.Context,
	currentCache store.CacheStores,
	brokenObjects []fallback.ObjectHash,
) error {
	_ = "STUB: not implemented"
	return nil
}

// Generate a fallback cache snapshot.

// Update the KongConfigBuilder with the fallback configuration and build the KongConfig.

// Report on configured Kubernetes objects if enabled for fallback configuration

// Configuration was successfully recovered with the fallback configuration. Store the last valid configuration.

// generateFallbackCache generates a fallback configuration based on the current cache and a set of broken objects.
// It will either exclude the broken objects from the cache or backfill them from the last valid cache snapshot
// depending on the UseLastValidConfigForFallback flag.
func (c *KongClient) generateFallbackCache(
	currentCache store.CacheStores,
	brokenObjects []fallback.ObjectHash,
) (s store.CacheStores, metadata fallback.GeneratedCacheMetadata, err error) {
	_ = "STUB: not implemented"
	return *new(store.CacheStores), *new(fallback.GeneratedCacheMetadata), nil
}

// extractBrokenObjectsFromUpdateError extracts broken objects from the UpdateError.
func extractBrokenObjectsFromUpdateError(err sendconfig.UpdateError) []fallback.ObjectHash {
	_ = "STUB: not implemented"
	return nil
}

// sendOutToGatewayClients will generate deck content (config) from the provided kong state
// and send it out to each of the configured gateway clients.
func (c *KongClient) sendOutToGatewayClients(
	ctx context.Context,
	s *kongstate.KongState,
	config sendconfig.Config,
	isFallback bool,
) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Should not store the configuration in last valid config because the configuration is not validated on Kong gateway.

// After a successful configuration update in DB mode,
// since only ONE gateway client is chosen to send requests and store SHA of latest configurations,
// we should propagate the SHA from the chosen client to other clients
// as well as they will pick the configuration from the shared database.

// If the last processed snapshot hash is not empty, we should set it to the clients as well.
// It can be empty when FallbackConfiguration feature gate is off.

// maybeUpdateKonnectKongState updates the KongState seen by Konnect if the konnectKongStateUpdater is set.
func (c *KongClient) maybeUpdateKonnectKongState(s *kongstate.KongState, isFallback bool) {
	_ = "STUB: not implemented"
	return
}

func (c *KongClient) sendToClient(
	ctx context.Context,
	client sendconfig.AdminAPIClient,
	s *kongstate.KongState,
	config sendconfig.Config,
	isFallback bool,
) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// apply the configuration update in Kong

// Only record events on applying configuration to Kong gateway here.
// Nil error is expected to be passed to indicate success.

// No error occurred.
// update the lastConfigSHA with the new updated checksum

// SetConfigStatusNotifier sets a notifier which notifies subscribers about configuration sending results.
// Currently, it is used for uploading the node status to Konnect control plane.
func (c *KongClient) SetConfigStatusNotifier(n clients.ConfigStatusNotifier) {
	_ = "STUB: not implemented"
	return
}

// SetKonnectKongStateUpdater sets the KonnectKongStateUpdater which updates the KongState seen by Konnect.
func (c *KongClient) SetKonnectKongStateUpdater(u KonnectKongStateUpdater) {
	_ = "STUB: not implemented"
	return
}

// -----------------------------------------------------------------------------
// Dataplane Client - Kong - Private
// -----------------------------------------------------------------------------

type sendDiagnosticFn func(meta diagnostics.DumpMeta, raw []byte)

// prepareSendDiagnosticFn generates sendDiagnosticFn.
// Diagnostics are sent only when provided diagnostic config (--dump-config) is set.
func prepareSendDiagnosticFn(
	ctx context.Context,
	logger logr.Logger,
	diagnosticConfig diagnostics.Client,
	targetState *kongstate.KongState,
	targetContent *file.Content,
	deckGenParams deckgen.GenerateDeckContentParams,
) sendDiagnosticFn {
	_ = "STUB: not implemented"
	return *new(sendDiagnosticFn)
}

// noop, diagnostics won't be sent

// Given that we can send multiple configs to this channel and
// the fact that the API that exposes that can only expose 1 config
// at a time it means that users utilizing the diagnostics API
// might not see exactly what they intend to see i.e. come failures
// or successfully send configs might be covered by those send
// later on but we're OK with this limitation of said API.

// triggerKubernetesObjectReport will update the KongClient with a set which
// enables filtering for which objects are currently applied to the data-plane,
// as well as updating the c.kubernetesObjectStatusQueue to queue those objects
// for reconciliation so their statuses can be properly updated.
func (c *KongClient) triggerKubernetesObjectReport(reportedObjects []client.Object, translationFailures []failures.ResourceFailure) {
	_ = "STUB: not implemented"
	// first a new set of the included objects for the most recent configuration
	// needs to be generated.
	return
}

// in some situations, objects with translation failures are reported:
// https://github.com/Kong/kubernetes-ingress-controller/issues/3364
// so we override the failed configuration status from translation failures.

// after the filter has been updated we signal the status queue so that the
// control-plane can update the Kubernetes object statuses for affected objs.
// this has to be done in a separate loop so that the filter is in place
// before the objects are enqueued, as the filter is used by the control-plane

func UniqueObjects(reportedObjects []client.Object, resourceFailures []failures.ResourceFailure) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// updateKubernetesObjectReportFilter overrides the internal object set with
// a new provided set.
func (c *KongClient) updateKubernetesObjectReportFilter(set k8sobj.ConfigurationStatusSet) {
	_ = "STUB: not implemented"
	return
}

// recordResourceFailureEvents records warning Events for each causing object in each input resource failure, with the
// provided reason.
func (c *KongClient) recordResourceFailureEvents(resourceFailures []failures.ResourceFailure, reason string) {
	_ = "STUB: not implemented"
	return
}

// recordApplyConfigurationEvents records event attached to KIC pod after KIC applied Kong configuration.
func (c *KongClient) recordApplyConfigurationEvents(err error, rootURL string, isFallback bool) {
	_ = "STUB: not implemented"
	return
}

// Can't record an event without a controller pod reference to attach to.

func (c *KongClient) logFallbackCacheMetadata(metadata fallback.GeneratedCacheMetadata) {
	_ = "STUB: not implemented"
	return
}

// Log excluded objects.

// Log backfilled objects.

func (c *KongClient) maybeSendFallbackConfigDiagnostics(ctx context.Context, generatedCacheMetadata fallback.GeneratedCacheMetadata) error {
	_ = "STUB: not implemented"
	return nil
}
