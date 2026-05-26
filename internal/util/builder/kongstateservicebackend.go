package builder

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
)

// KongstateServiceBackendBuilder is a builder for KongstateServiceBackend.
// Primarily used for testing.
type KongstateServiceBackendBuilder struct {
	name      string
	namespace string
	weight    *int32
	portDef   kongstate.PortDef
	t         kongstate.ServiceBackendType
}

func NewKongstateServiceBackend(name string) *KongstateServiceBackendBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *KongstateServiceBackendBuilder) WithNamespace(namespace string) *KongstateServiceBackendBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *KongstateServiceBackendBuilder) WithWeight(weight int) *KongstateServiceBackendBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *KongstateServiceBackendBuilder) WithPortNumber(port int) *KongstateServiceBackendBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *KongstateServiceBackendBuilder) WithPortName(port string) *KongstateServiceBackendBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *KongstateServiceBackendBuilder) WithType(t kongstate.ServiceBackendType) *KongstateServiceBackendBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *KongstateServiceBackendBuilder) MustBuild() kongstate.ServiceBackend {
	_ = "STUB: not implemented"
	// Default to Kubernetes Service backend type if not specified.
	return *new(kongstate.ServiceBackend)
}

// Default to default namespace if not specified.

// This should never happen. If it does, it's a bug that will be discovered in tests as the builder
// is used in tests only.
