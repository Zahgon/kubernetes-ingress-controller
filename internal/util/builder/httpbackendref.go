package builder

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// HTTPBackendRefBuilder is a builder for gateway api HTTPBackendRef.
// Will set default values, as specified in the gateway API, for fields that are not set.
// Primarily used for testing.
type HTTPBackendRefBuilder struct {
	httpBackendRef gatewayapi.HTTPBackendRef
}

func NewHTTPBackendRef(name string) *HTTPBackendRefBuilder { _ = "STUB: not implemented"; return nil }

// default value

func (b *HTTPBackendRefBuilder) Build() gatewayapi.HTTPBackendRef {
	_ = "STUB: not implemented"
	return *new(gatewayapi.HTTPBackendRef)
}

func (b *HTTPBackendRefBuilder) ToSlice() []gatewayapi.HTTPBackendRef {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPBackendRefBuilder) WithPort(port int) *HTTPBackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPBackendRefBuilder) WithWeight(weight int) *HTTPBackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPBackendRefBuilder) WithKind(kind string) *HTTPBackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPBackendRefBuilder) WithGroup(group string) *HTTPBackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPBackendRefBuilder) WithNamespace(namespace string) *HTTPBackendRefBuilder {
	_ = "STUB: not implemented"
	return nil
}
