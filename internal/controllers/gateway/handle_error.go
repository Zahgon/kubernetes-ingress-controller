package gateway

import (
	"github.com/go-logr/logr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// handleUpdateError is a helper function to handle errors that occur when updating
// an object or its status.
// If the error is a conflict, it will return a requeue result.
// Otherwise, it will return the provided error.
func handleUpdateError(err error, log logr.Logger, obj client.Object) (ctrl.Result, error) {
	_ = "STUB: not implemented"
	return *new(ctrl.Result), nil
}
