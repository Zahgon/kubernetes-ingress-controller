package builder

import (
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
)

// EndpointPortBuilder is a builder for discovery v1 EndpointPort.
// Primarily used for testing.
type EndpointPortBuilder struct {
	ep discoveryv1.EndpointPort
}

func NewEndpointPort(port int32) *EndpointPortBuilder { _ = "STUB: not implemented"; return nil }

// WithProtocol sets the protocol on the endpoint port.
func (b *EndpointPortBuilder) WithProtocol(proto corev1.Protocol) *EndpointPortBuilder {
	_ = "STUB: not implemented"
	return nil
}

// WithName sets the name on the endpoint port.
func (b *EndpointPortBuilder) WithName(name string) *EndpointPortBuilder {
	_ = "STUB: not implemented"
	return nil
}

// Build returns the configured EndpointPort.
func (b *EndpointPortBuilder) Build() discoveryv1.EndpointPort {
	_ = "STUB: not implemented"

	// IntoSlice returns the configured EndpointPort in a slice.
	return *new(discoveryv1.EndpointPort)
}

func (b *EndpointPortBuilder) IntoSlice() []discoveryv1.EndpointPort {
	_ = "STUB: not implemented"
	return nil
}
