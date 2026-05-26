package failures

import (
	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// ResourceFailureReasonUnknown is used when no specific message is specified when creating a ResourceFailure.
	ResourceFailureReasonUnknown = "unknown"
)

// ResourceFailure represents an error encountered when processing one or more Kubernetes resources into Kong
// configuration.
type ResourceFailure struct {
	causingObjects []client.Object
	message        string
}

// NewResourceFailure creates a ResourceFailure with a message that should be a human-readable explanation
// of the error message, and a causingObjects slice that specifies what objects have caused the error.
func NewResourceFailure(reason string, causingObjects ...client.Object) (ResourceFailure, error) {
	_ = "STUB: not implemented"
	return *new(ResourceFailure), nil
}

// CausingObjects returns a slice of objects involved in a resource processing failure.
func (p ResourceFailure) CausingObjects() []client.Object { _ = "STUB: not implemented"; return nil }

// Message returns a human-readable message describing the cause of the failure.
func (p ResourceFailure) Message() string {
	_ = "STUB: not implemented"

	// ResourceFailuresCollector collects resource failures across different stages of resource processing.
	return ""
}

type ResourceFailuresCollector struct {
	failures []ResourceFailure
	logger   logr.Logger
}

func NewResourceFailuresCollector(logger logr.Logger) *ResourceFailuresCollector {
	_ = "STUB: not implemented"
	return nil
}

// PushResourceFailure adds a resource processing failure to the collector and logs it.
func (c *ResourceFailuresCollector) PushResourceFailure(reason string, causingObjects ...client.Object) {
	_ = "STUB: not implemented"
	return
}

// logResourceFailure logs an error with a resource processing failure message for each causing object.
func (c *ResourceFailuresCollector) logResourceFailure(reason string, causingObjects ...client.Object) {
	_ = "STUB: not implemented"
	return
}

// PopResourceFailures returns all resource processing failures stored in the collector and clears the collector's
// stored failures. The collector can then be reused for the next iteration of the process it tracks.
func (c *ResourceFailuresCollector) PopResourceFailures() []ResourceFailure {
	_ = "STUB: not implemented"
	return nil
}
