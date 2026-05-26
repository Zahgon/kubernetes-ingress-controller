package adminapi

import (
	"sync"
	"time"

	"github.com/jpillora/backoff"
	"github.com/kong/go-kong/kong"
)

const (
	KonnectBackoffInitialInterval = time.Second * 3
	KonnectBackoffMaxInterval     = time.Minute * 15
	KonnectBackoffMultiplier      = 2
)

type Clock interface {
	Now() time.Time
}

// KonnectBackoffStrategy keeps track of Konnect config push backoffs.
//
// It takes into account:
// - a regular exponential backoff that is incremented on every Update failure,
// - a last failed configuration hash (where we skip Update until a config changes).
//
// It's important to note that KonnectBackoffStrategy can use the latter (config hash)
// because of the nature of the one-directional integration where KIC is the only
// component responsible for populating configuration of Konnect's Control Plane.
// In case that changes in the future (e.g. manual modifications to parts of the
// configuration are allowed on Konnect side for some reason), we might have to
// drop this part of the backoff strategy.
type KonnectBackoffStrategy struct {
	b                    *backoff.Backoff
	nextAttempt          time.Time
	clock                Clock
	lastFailedConfigHash []byte

	lock sync.RWMutex
}

func NewKonnectBackoffStrategy(clock Clock) *KonnectBackoffStrategy {
	_ = "STUB: not implemented"
	return nil
}

func (s *KonnectBackoffStrategy) CanUpdate(configHash []byte) (bool, string) {
	_ = "STUB: not implemented"
	return false, ""
}

// The exponential backoff duration is satisfied.
// In case of the first attempt it will be satisfied as s.nextAttempt will be a zero value which is always in the past.

// The configuration we're attempting to update is not the same faulty config we've already tried pushing.

// In case both conditions are satisfied, we're good to make an attempt.

// Otherwise, we build a human-readable explanation of why the update cannot be performed at this point in time.

func (s *KonnectBackoffStrategy) RegisterUpdateFailure(err error, configHash []byte) {
	_ = "STUB: not implemented"
	return
}

// If it's neither of the specific cases above, we just increment the standard exponential backoff.

func (s *KonnectBackoffStrategy) RegisterUpdateSuccess() { _ = "STUB: not implemented"; return }

func (s *KonnectBackoffStrategy) handleTooManyRequests(tooManyRequestsErr *kong.APIError) {
	_ = "STUB: not implemented"
	return
}

// In case we get 429 with details embedded, we just retry after the suggested Retry-After time.

// In case the details for 429 are missing, we retry after the standard exponential backoff time.

// Despite whether we've got details or not, we prune the last failed config hash to not block update after the
// period we set up above.

func (s *KonnectBackoffStrategy) handleGenericClientError(configHash []byte) {
	_ = "STUB: not implemented"
	// We increment the standard exponential backoff time and store the faulty config hash to prevent pushing it again.
	return
}

func (s *KonnectBackoffStrategy) incrementExponentialBackoff() {
	_ = "STUB: not implemented"
	// Backoff.Duration() call returns backoff time we need to wait until next attempt.
	// It also increments the internal attempts counter so the next time we call it, the
	// duration will be multiplied accordingly.
	return
}

// We're storing the exact point in time after which we'll be allowed to perform the next update attempt.

func (s *KonnectBackoffStrategy) whyCannotUpdate(
	timeLeft time.Duration,
	isTheSameFaultyConfig bool,
) string {
	_ = "STUB: not implemented"
	return ""
}
