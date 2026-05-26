package builder

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// HTTPRouteFilterBuilder is a builder for gateway api HTTPRouteMatch.
// Primarily used for testing.
type HTTPRouteFilterBuilder struct {
	httpRouteFilter gatewayapi.HTTPRouteFilter
}

func (b *HTTPRouteFilterBuilder) Build() gatewayapi.HTTPRouteFilter {
	_ = "STUB: not implemented"
	return *

	// NewHTTPRouteRequestRedirectFilter builds a request redirect HTTPRoute filter.
	new(gatewayapi.HTTPRouteFilter)
}

func NewHTTPRouteRequestRedirectFilter() *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}

// WithRequestRedirectScheme sets scheme of request redirect filter.
func (b *HTTPRouteFilterBuilder) WithRequestRedirectScheme(scheme string) *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}

// WithRequestRedirectHost sets host of request redirect filter.
func (b *HTTPRouteFilterBuilder) WithRequestRedirectHost(host string) *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}

// WithRequestRedirectStatusCode sets status code of response in request redirect filter.
func (b *HTTPRouteFilterBuilder) WithRequestRedirectStatusCode(code int) *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteFilterBuilder) WithRequestRedirectPathModifier(modifierType gatewayapi.HTTPPathModifierType, path string) *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}

// NewHTTPRouteRequestHeaderModifierFilter builds a request header modifier HTTPRoute filter.
func NewHTTPRouteRequestHeaderModifierFilter() *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteFilterBuilder) WithRequestHeaderAdd(headers []gatewayapi.HTTPHeader) *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteFilterBuilder) WithRequestHeaderSet(headers []gatewayapi.HTTPHeader) *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteFilterBuilder) WithRequestHeaderRemove(headerNames []string) *HTTPRouteFilterBuilder {
	_ = "STUB: not implemented"
	return nil
}
