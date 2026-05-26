package mocks

import (
	"sync"
	"time"
)

const (
	// This is irrelevant for the ticker, but we need to pass something to NewTicker.
	// The reason for this is that the ticker is used in the license agent, which
	// uses a non trivial logic to determine the polling period based on the state
	// of license retrieval.
	// This might be changed in the future if it doesn't fit the future needs.
	initialTickerDuration = 1000 * time.Hour
)

func NewTicker() *Ticker { _ = "STUB: not implemented"; return nil }

type Ticker struct {
	lock     sync.RWMutex
	sigClose chan struct{}
	d        time.Duration
	ch       chan time.Time
	time     time.Time
	lastTick time.Time
}

func (t *Ticker) Stop() { _ = "STUB: not implemented"; return }

func (t *Ticker) Channel() <-chan time.Time { _ = "STUB: not implemented"; return nil }

func (t *Ticker) Now() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

func (t *Ticker) Reset(d time.Duration) { _ = "STUB: not implemented"; return }

func (t *Ticker) Add(d time.Duration) { _ = "STUB: not implemented"; return }
