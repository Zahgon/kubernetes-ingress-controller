package multiinstance

import "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager"

// InstanceWithIDAlreadyScheduledError is an error indicating that an instance with the same ID is already scheduled.
type InstanceWithIDAlreadyScheduledError struct {
	id manager.ID
}

func NewInstanceWithIDAlreadyScheduledError(id manager.ID) InstanceWithIDAlreadyScheduledError {
	_ = "STUB: not implemented"
	return *new(InstanceWithIDAlreadyScheduledError)
}

func (e InstanceWithIDAlreadyScheduledError) Error() string { _ = "STUB: not implemented"; return "" }

// InstanceNotFoundError is an error indicating that an instance with the given ID was not found in the manager.
// It can indicate that the instance was never scheduled or was stopped.
type InstanceNotFoundError struct {
	id manager.ID
}

func NewInstanceNotFoundError(id manager.ID) InstanceNotFoundError {
	_ = "STUB: not implemented"
	return *new(InstanceNotFoundError)
}

func (e InstanceNotFoundError) Error() string { _ = "STUB: not implemented"; return "" }
