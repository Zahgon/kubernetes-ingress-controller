package builder

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// BackendRefBuilder is a builder for gateway api BackendRef.
// Will set default values, as specified in the gateway API, for fields that are not set.
// Primarily used for testing.
type BackendRefBuilder struct {
	backendRef gatewayapi.BackendRef
}

func NewBackendRef(name string) *BackendRefBuilder { _ = "STUB: not implemented"; return nil }

// default value

func (b *BackendRefBuilder) Build() gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return *new(gatewayapi.BackendRef)
}

func (b *BackendRefBuilder) ToSlice() []gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return nil
}

func (b *BackendRefBuilder) WithPort(port int) *BackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *BackendRefBuilder) WithWeight(weight int) *BackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *BackendRefBuilder) WithKind(kind string) *BackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *BackendRefBuilder) WithGroup(group string) *BackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *BackendRefBuilder) WithNamespace(namespace string) *BackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}
