package envtest

import (
	"context"
	"testing"

	"github.com/go-logr/logr"
	"go.uber.org/zap/zaptest/observer"
)

type LogsObserver interface {
	// All returns all the logs that have been observed so far.
	All() []observer.LoggedEntry
}

// CreateTestLogger creates a logger for use in tests.
// It returns the logger - which is also added to the context - and the observer
// which can be used to dump logs if the test fails.
func CreateTestLogger(ctx context.Context) (context.Context, logr.Logger, LogsObserver) {
	_ = "STUB: not implemented"
	return *new(context.Context), *new(logr.Logger), *new(LogsObserver)
}

// NOTE: do not use ctrl.SetLogger() because that would prevent the tests to
// pass when run with flag -count N with N > 1 because SetLogger() will only
// set the logger once.

// DumpLogsIfTestFailed dumps the provided logs the if the test failed.
func DumpLogsIfTestFailed(t *testing.T, logs LogsObserver) { _ = "STUB: not implemented"; return }
