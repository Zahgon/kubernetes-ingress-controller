package manager

// ID is a unique identifier for the Kong Ingress Controller instance.
// It can be an arbitrary string that is unique across all instances.
type ID struct {
	id string
}

// NewRandomID generates a new random manager ID.
func NewRandomID() ID { _ = "STUB: not implemented"; return *new(ID) }

// NewID creates a new manager ID from a string (e.g. a Kubernetes object UID).
func NewID(s string) (ID, error) { _ = "STUB: not implemented"; return *new(ID), nil }

// String returns the string representation (usable for various APIs) of the manager ID.
func (id ID) String() string { _ = "STUB: not implemented"; return "" }
