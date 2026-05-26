package dataplane

import (
	"context"
	"sync"
	"time"

	"github.com/go-logr/logr"

	dpconf "github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/config"
)

// -----------------------------------------------------------------------------
// Dataplane Synchronizer - Public Vars
// -----------------------------------------------------------------------------

const (
	// DefaultSyncSeconds indicates the time.Duration (minimum) that will occur between
	// updates to the DataplaneClient.
	//
	// This default was based on local testing wherein it appeared sub-second updates
	// to the Admin API could be problematic (or at least operate differently) based on
	// which storage backend was in use (i.e. "dbless", "postgres"). This is a workaround
	// for improvements we still need to investigate upstream.
	//
	// See Also: https://github.com/Kong/kubernetes-ingress-controller/issues/1398
	DefaultSyncSeconds float32 = 3.0

	DefaultCacheSyncWaitDuration = 5 * time.Second
)

// -----------------------------------------------------------------------------
// Synchronizer - Public Types
// -----------------------------------------------------------------------------

// Synchronizer is a threadsafe object which starts a goroutine to updates
// the data-plane at regular intervals.
type Synchronizer struct {
	logger logr.Logger

	// dataplane client to send updates to the Kong Admin API
	dataplaneClient Client
	dbMode          dpconf.DBMode

	// server configuration, flow control, channels and utility attributes
	stagger         time.Duration
	syncTicker      *time.Ticker
	configApplied   bool
	isServerRunning bool
	initWaitPeriod  time.Duration

	lock sync.RWMutex
}

type SynchronizerOption func(*Synchronizer)

// WithStagger returns a SynchronizerOption which sets the stagger period.
func WithStagger(period time.Duration) SynchronizerOption {
	_ = "STUB: not implemented"
	return *new(SynchronizerOption)
}

// WithInitCacheSyncDuration returns a SynchronizerOption which sets the initial wait period.
func WithInitCacheSyncDuration(period time.Duration) SynchronizerOption {
	_ = "STUB: not implemented"
	return *new(SynchronizerOption)
}

// NewSynchronizer will provide a new Synchronizer object with a specified
// stagger time for data-plane updates to occur. Note that this starts some
// background goroutines and the caller is resonsible for marking the provided
// context.Context as "Done()" to shut down the background routines.
func NewSynchronizer(logger logr.Logger, client Client, opts ...SynchronizerOption) (*Synchronizer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// -----------------------------------------------------------------------------
// Synchronizer - Public Methods
// -----------------------------------------------------------------------------

// Start starts the goroutine synchronization server that will perform an
// Update() on the provided dataplane.Client according to the provided stagger
// time, or using the DefaultSyncSeconds if not otherwise provided.
//
// To stop the server, the provided context must be Done().
func (p *Synchronizer) Start(ctx context.Context) error {
	_ = "STUB: not implemented"

	// This is a temporary mitigation to allow some time for controllers to
	// populate their dataplaneClient cache.
	return nil
}

// IsRunning informs the caller whether the synchronization server is running.
func (p *Synchronizer) IsRunning() bool { _ = "STUB: not implemented"; return false }

// IsReady indicates whether the synchronizer is actively able to synchronize
// configuration to the dataplane. It's similar to IsRunning() but reports
// on whether configuration can actually be successful and is also used as part
// of a controller-runtime Runnable interface to wait for readiness before
// starting controllers.
func (p *Synchronizer) IsReady() bool { _ = "STUB: not implemented"; return false }

// If the proxy is has no database, it is only ready after a successful sync
// Otherwise, it has no configuration loaded

// If the proxy has a database, it is ready immediately
// It will load existing configuration from the database

// NeedLeaderElection implements the controller-runtime Runnable interface to
// inform the controller manager whether leadership election is needed, which
// is always true in our case.
func (p *Synchronizer) NeedLeaderElection() bool {
	_ = "STUB: not implemented"

	// -----------------------------------------------------------------------------
	// Synchronizer - Private Methods - Server Utilities
	// -----------------------------------------------------------------------------
	return false
}

// startUpdateServer runs a server in a background goroutine that is responsible for
// updating the kong proxy backend at regular intervals.
func (p *Synchronizer) startUpdateServer(ctx context.Context) { _ = "STUB: not implemented"; return }

// -----------------------------------------------------------------------------
// Synchronizer - Private Methods - Helper
// -----------------------------------------------------------------------------

// markConfigApplied marks that config has been applied.
func (p *Synchronizer) markConfigApplied() { _ = "STUB: not implemented"; return }
