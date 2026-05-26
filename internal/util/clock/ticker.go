package clock

import "time"

const (
	// This is irrelevant for the ticker, but we need to pass something to NewTicker.
	// The reason for this is that the ticker is used in the license agent, which
	// uses a non trivial logic to determine the polling period based on the state
	// of license retrieval.
	// This might be changed in the future if it doesn't fit the future needs.
	initialTickerDuration = 1000 * time.Hour
)

func NewTicker() *TimeTicker { _ = "STUB: not implemented"; return nil }

func NewTickerWithDuration(d time.Duration) *TimeTicker { _ = "STUB: not implemented"; return nil }

type TimeTicker struct {
	ticker *time.Ticker
}

func (t *TimeTicker) Stop() { _ = "STUB: not implemented"; return }

func (t *TimeTicker) Channel() <-chan time.Time { _ = "STUB: not implemented"; return nil }

func (t *TimeTicker) Reset(d time.Duration) { _ = "STUB: not implemented"; return }
