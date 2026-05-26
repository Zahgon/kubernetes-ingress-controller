package builder

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// ServicePortBuilder is a builder for core v1 ServicePort.
// Primarily used for testing.
type ServicePortBuilder struct {
	sp corev1.ServicePort
}

func NewServicePort() *ServicePortBuilder { _ = "STUB: not implemented"; return nil }

// WithNodePort sets the target port on the service port.
func (b *ServicePortBuilder) WithNodePort(port int32) *ServicePortBuilder {
	_ = "STUB: not implemented"
	return nil
}

// WithTargetPort sets the target port on the service port.
func (b *ServicePortBuilder) WithTargetPort(targetport intstr.IntOrString) *ServicePortBuilder {
	_ = "STUB: not implemented"
	return nil
}

// WithPort sets the port on the service port.
func (b *ServicePortBuilder) WithPort(port int32) *ServicePortBuilder {
	_ = "STUB: not implemented"
	return nil

	// WithAppProtocol sets the app protocol on the service port.
}

func (b *ServicePortBuilder) WithAppProtocol(appproto string) *ServicePortBuilder {
	_ = "STUB: not implemented"
	return nil
}

// WithProtocol sets the protocol on the service port.
func (b *ServicePortBuilder) WithProtocol(proto corev1.Protocol) *ServicePortBuilder {
	_ = "STUB: not implemented"
	return nil
}

// WithName sets the name on the service port.
func (b *ServicePortBuilder) WithName(name string) *ServicePortBuilder {
	_ = "STUB: not implemented"
	return nil

	// Build returns the configured ServicePort.
}

func (b *ServicePortBuilder) Build() corev1.ServicePort {
	_ = "STUB: not implemented"

	// IntoSlice returns the configured ServicePort in a slice.
	return *new(corev1.ServicePort)
}

func (b *ServicePortBuilder) IntoSlice() []corev1.ServicePort {
	_ = "STUB: not implemented"
	return nil
}
