package builder

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// HTTPRouteMatchBuilder is a builder for gateway api HTTPRouteMatch.
// Primarily used for testing.
// Please note that some methods are not provided yet, as we
// don't need them yet. Feel free to add them as needed.
type HTTPRouteMatchBuilder struct {
	httpRouteMatch gatewayapi.HTTPRouteMatch
}

func NewHTTPRouteMatch() *HTTPRouteMatchBuilder { _ = "STUB: not implemented"; return nil }

func (b *HTTPRouteMatchBuilder) Build() gatewayapi.HTTPRouteMatch {
	_ = "STUB: not implemented"
	return *new(gatewayapi.HTTPRouteMatch)
}

func (b *HTTPRouteMatchBuilder) ToSlice() []gatewayapi.HTTPRouteMatch {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithPathPrefix(pathPrefix string) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithPathRegex(pathRegexp string) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithPathExact(pathRegexp string) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithPathType(pathValuePtr *string, pathTypePtr *gatewayapi.PathMatchType) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithQueryParam(name, value string) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithQueryParamRegex(name, value string) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithMethod(method gatewayapi.HTTPMethod) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithHeader(name, value string) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *HTTPRouteMatchBuilder) WithHeaderRegex(name, value string) *HTTPRouteMatchBuilder {
	_ = "STUB: not implemented"
	return nil
}
