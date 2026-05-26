package gateway

import (
	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// -----------------------------------------------------------------------------
// Logging Utilities
// -----------------------------------------------------------------------------

// debug is an alias for the longer log.V(util.DebugLevel).Info for convenience.
func debug(log logr.Logger, obj client.Object, msg string, keysAndValues ...any) {
	_ = "STUB: not implemented"
	return
}

// info is an alias for the longer log.V(util.InfoLevel).Info for convenience.
func info(log logr.Logger, obj client.Object, msg string, keysAndValues ...any) {
	_ = "STUB: not implemented" //nolint:unparam
	return
}
