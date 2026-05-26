package license

import (
	"context"
	"sync"
	"time"

	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	"github.com/samber/mo"
)

const (
	// DefaultPollingPeriod is the period at which the license agent will poll for license updates by default.
	DefaultPollingPeriod = time.Hour * 12

	// DefaultInitialPollingPeriod is the period at which the license agent will poll for a license until it retrieves
	// one.
	DefaultInitialPollingPeriod = time.Minute

	// PollingTimeout is the timeout for retrieving a license from upstream.
	PollingTimeout = time.Minute * 5
)

// Getter is an interface for getting a Kong Enterprise license.
type Getter interface {
	// GetLicense returns an optional license.
	GetLicense() mo.Option[kong.License]
}

// KonnectLicense is a license retrieved from Konnect.
type KonnectLicense struct {
	ID        string
	Payload   string
	UpdatedAt time.Time
}

type KonnectLicenseClient interface {
	Get(ctx context.Context) (mo.Option[KonnectLicense], error)
}

type AgentOpt func(*Agent)

// WithInitialPollingPeriod sets the initial polling period for the license agent.
func WithInitialPollingPeriod(initialPollingPeriod time.Duration) AgentOpt {
	_ = "STUB: not implemented"
	return *new(AgentOpt)
}

// WithPollingPeriod sets the regular polling period for the license agent.
func WithPollingPeriod(regularPollingPeriod time.Duration) AgentOpt {
	_ = "STUB: not implemented"
	return *new(AgentOpt)
}

type Ticker interface {
	Stop()
	Channel() <-chan time.Time
	Reset(d time.Duration)
}

// WithTicker sets the ticker in Agent. This is useful for testing.
// Ticker doesn't define the period, it defines the implementation of ticking.
func WithTicker(t Ticker) AgentOpt { _ = "STUB: not implemented"; return *new(AgentOpt) }

// NewAgent creates a new license agent that retrieves a license from the given url once every given period.
func NewAgent(
	konnectLicenseClient KonnectLicenseClient,
	logger logr.Logger,
	opts ...AgentOpt,
) *Agent {
	_ = "STUB: not implemented"
	return nil
}

// Note: the ticker defines the implementation of ticking, not the period.

// Agent handles retrieving a Kong license and providing it to other KIC subsystems.
type Agent struct {
	logger               logr.Logger
	konnectLicenseClient KonnectLicenseClient
	initialPollingPeriod time.Duration
	regularPollingPeriod time.Duration
	ticker               Ticker
	startedCh            chan struct{}

	// cachedLicense is the current license retrieved from upstream. It's optional because we may not have retrieved a
	// license yet.
	cachedLicense mo.Option[KonnectLicense]
	mutex         sync.RWMutex
}

// NeedLeaderElection indicates if the Agent requires leadership to run. It always returns true.
func (a *Agent) NeedLeaderElection() bool {
	_ = "STUB: not implemented"

	// Start starts the Agent. It attempts to pull an initial license from upstream, and then polls for updates on a
	// regular period, either the agent's initialPollingPeriod if it has not yet obtained a license or regularPollingPeriod if it has.
	return false
}

func (a *Agent) Start(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// If that happens, GetLicense() will return no license until we retrieve a valid one in polling.

// GetLicense returns the agent's current license as a go-kong License struct. It omits the origin timestamps,
// as Kong will auto-populate these when adding the license to its config database.
// It's optional because we may not have retrieved a license yet.
func (a *Agent) GetLicense() mo.Option[kong.License] { _ = "STUB: not implemented"; return nil }

// Started returns a channel which will be closed when the Agent has started.
func (a *Agent) Started() <-chan struct{} {
	_ = "STUB: not implemented"

	// runPollingLoop updates the license on a regular period until the context is cancelled.
	// It will run at a faster period initially, and then switch to the regular period once a license is retrieved.
	return nil
}

func (a *Agent) runPollingLoop(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Reset the ticker to run with the expected period which may change after we receive the license.

func (a *Agent) resolvePollingPeriod() time.Duration {
	_ = "STUB: not implemented"
	// If we already have a license, start with the regular polling period (happy path) ...
	return *new(time.Duration)
}

// ... otherwise, start with the initial polling period which is shorter by default (to get a license faster
// when it appears, e.g. when a user upgrades from Free to Enterprise tier).

// reconcileLicenseWithKonnect retrieves a license from upstream and caches it if it is newer than the cached license or there is no cached license.
func (a *Agent) reconcileLicenseWithKonnect(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

// If we get no license from Konnect, we cannot do anything.

func (a *Agent) retrieveLicenseFromUpstream(ctx context.Context) (mo.Option[KonnectLicense], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *Agent) updateCache(license KonnectLicense) { _ = "STUB: not implemented"; return }
