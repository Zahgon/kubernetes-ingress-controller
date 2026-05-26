package sendconfig

import (
	"github.com/go-logr/logr"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/failures"
)

// resourceErrorsToResourceFailures translates a slice of ResourceError to a slice of failures.ResourceFailure.
func resourceErrorsToResourceFailures(resourceErrors []ResourceError, logger logr.Logger) []failures.ResourceFailure {
	_ = "STUB: not implemented"
	return nil
}
