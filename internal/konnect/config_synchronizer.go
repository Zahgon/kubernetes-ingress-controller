package konnect

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/go-logr/logr"
	"github.com/kong/go-database-reconciler/pkg/file"
	"github.com/samber/mo"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/clients"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/sendconfig"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/metrics"
)

type ClientFactory interface {
	NewKonnectClient(ctx context.Context) (*adminapi.KonnectClient, error)
}

// ConfigSynchronizer runs a loop to upload the translated Kong configuration to Konnect periodically.
type ConfigSynchronizer struct {
	logger               logr.Logger
	kongConfig           sendconfig.Config
	konnectClientFactory ClientFactory

	metricsRecorder        metrics.Recorder
	updateStrategyResolver sendconfig.UpdateStrategyResolver
	configChangeDetector   sendconfig.ConfigurationChangeDetector
	configStatusNotifier   clients.ConfigStatusNotifier

	syncTicker Ticker

	konnectAdminClient     *adminapi.KonnectClient
	konnectAdminClientLock sync.RWMutex

	targetKongState mo.Option[TargetKongState]
	configLock      sync.RWMutex

	// synchronizerID is the identifier to mark the ConfigSynchronizer instance.
	synchronizerID string
	// serialNumber is the serial number to mark the loop round of config synchronization.
	serialNumber atomic.Uint32
}

// TargetKongState wraps the Kong state to be uploaded to Konnect and indicates whether the configuration is a fallback
// configuration.
type TargetKongState struct {
	*kongstate.KongState

	// IsFallback indicates whether the configuration is a fallback configuration.
	IsFallback bool
}

// TargetContent wraps the deck content to be uploaded to Konnect and indicates whether the configuration is a fallback
// configuration.
type TargetContent struct {
	*file.Content

	// IsFallback indicates whether the configuration is a fallback configuration.
	IsFallback bool
}

type ConfigSynchronizerParams struct {
	Logger                 logr.Logger
	KongConfig             sendconfig.Config
	ConfigUploadTicker     Ticker
	KonnectClientFactory   ClientFactory
	UpdateStrategyResolver sendconfig.UpdateStrategyResolver
	ConfigChangeDetector   sendconfig.ConfigurationChangeDetector
	ConfigStatusNotifier   clients.ConfigStatusNotifier
	MetricsRecorder        metrics.Recorder
	SynchronizerID         string
}

func NewConfigSynchronizer(p ConfigSynchronizerParams) *ConfigSynchronizer {
	_ = "STUB: not implemented"
	return nil
}

var _ manager.LeaderElectionRunnable = &ConfigSynchronizer{}

// Start starts the loop to receive configuration and upload configuration to Konnect.
func (s *ConfigSynchronizer) Start(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

// We failed to set up Konnect client. We cannot proceed with running the synchronizer.
// As it's a manager runnable, we'll wait for the context to be done and return only then to not break the
// manager's start process.

// Set the Konnect client to be used to upload configuration and start the synchronizer main loop.

// NeedLeaderElection returns true to indicate that this runnable requires leader election.
// This is required to ensure that only one instance of the synchronizer is running at a time.
func (s *ConfigSynchronizer) NeedLeaderElection() bool {
	_ = "STUB: not implemented"

	// UpdateKongState updates the Kong state to be uploaded to Konnect asynchronously. It may not update the state if
	// the Konnect client is not initialized yet.
	return false
}

func (s *ConfigSynchronizer) UpdateKongState(ks *kongstate.KongState, isFallbackConfig bool) {
	_ = "STUB: not implemented"
	// Running the update in a goroutine to not block the caller (i.e. KongClient) as we want to make Konnect updates
	// affect the critical path as little as possible.
	return
}

// Update the target configuration to be picked up by the synchronizer loop.

// currentContent takes the current KongState (if available) and generates the deck content to be uploaded to Konnect.
// It returns the deck content and a boolean indicating whether the configuration is available or not.
func (s *ConfigSynchronizer) currentContent(ctx context.Context) (TargetContent, bool) {
	_ = "STUB: not implemented"
	// Konnect client may not be initialized yet as that happens asynchronously after the synchronizer is started.
	// UpdateKongState may be called before the initialization completes.
	return *new(TargetContent), false
}

// Konnect client not initialized yet. Cannot generate deck content yet.

// No configuration received yet.

// Sanitize the configuration dumps if configured to do so.

// Generate the deck content to be uploaded to Konnect. It may issue some API calls to Konnect to get additional
// information like plugin schemas.

// KonnectClientInitialized returns true if the Konnect client is initialized and ready to upload configuration.
func (s *ConfigSynchronizer) KonnectClientInitialized() bool {
	_ = "STUB: not implemented"
	return false
}

// run starts the loop uploading the current configuration to Konnect.
func (s *ConfigSynchronizer) run(ctx context.Context) { _ = "STUB: not implemented"; return }

func (s *ConfigSynchronizer) handleConfigSynchronizationTick(ctx context.Context) {
	_ = "STUB: not implemented"
	// Add values about the sync round in the context.
	return
}

// Get the latest configuration copy to upload to Konnect. We don't want to hold the lock for a long time to prevent
// blocking the update of the configuration.

// Upload the configuration to Konnect.

// uploadConfig sends the given configuration to Konnect.
func (s *ConfigSynchronizer) uploadConfig(
	ctx context.Context,
	logger logr.Logger,
	client *adminapi.KonnectClient,
	targetContent TargetContent,
) error {
	_ = "STUB: not implemented"
	// Remove consumers in target content if consumer sync is disabled.
	return nil
}

// Konnect client does not upload custom entities.

// logKonnectErrors logs details of each error response returned from Konnect API.
func logKonnectErrors(logger logr.Logger, err error) { _ = "STUB: not implemented"; return }
