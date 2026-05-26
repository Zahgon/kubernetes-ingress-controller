package util

// UUIDGenerator is an interface to generate UUIDs.
type UUIDGenerator interface {
	NewString() string
}

// DefaultUUIDGenerator is the default implementation of UUIDGenerator.
type DefaultUUIDGenerator struct{}

func (DefaultUUIDGenerator) NewString() string { _ = "STUB: not implemented"; return "" }
