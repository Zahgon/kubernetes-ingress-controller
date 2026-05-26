package helpers

import (
	"context"
)

type CleanupFunc func(context.Context) error

// ExitOnErrWithCode is a helper function meant for us in the test.Main to simplify failing and exiting
// the tests under unrecoverable error conditions. It will also attempt to perform any cluster
// cleaning necessary before exiting.
func ExitOnErrWithCode(ctx context.Context, err error, exitCode int, fns ...CleanupFunc) {
	_ = "STUB: not implemented"
	return
}

// ExitOnErr is a wrapper around exitOnErrorWithCode that defaults to using the ExitCodeEnvSetupFailed
// exit code. This function is meant for convenience to wrap errors in setup that are hard to predict.
func ExitOnErr(ctx context.Context, err error) { _ = "STUB: not implemented"; return }
