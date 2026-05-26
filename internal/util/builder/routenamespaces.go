package builder

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// RouteNamespacesBuilder is a builder for gateway api RouteNamespaces.
// Will set default values, as specified in the gateway API, for fields that are not set.
// Primarily used for testing.
type RouteNamespacesBuilder struct {
	routeNamespaces gatewayapi.RouteNamespaces
}

func NewRouteNamespaces() *RouteNamespacesBuilder { _ = "STUB: not implemented"; return nil }

// Build returns the configured RouteNamespaces.
func (b *RouteNamespacesBuilder) Build() *gatewayapi.RouteNamespaces {
	_ = "STUB: not implemented"
	return nil
}

func (b *RouteNamespacesBuilder) FromSame() *RouteNamespacesBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *RouteNamespacesBuilder) FromAll() *RouteNamespacesBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *RouteNamespacesBuilder) FromSelector(s *metav1.LabelSelector) *RouteNamespacesBuilder {
	_ = "STUB: not implemented"
	return nil
}
