package kongstate

import (
	"github.com/kong/go-kong/kong"
	corev1 "k8s.io/api/core/v1"

	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

const (
	KongHashOnTypeHeader     string = "header"
	KongHashOnTypeCookie     string = "cookie"
	KongHashOnTypeQueryArg   string = "query_arg"
	KongHashOnTypeURICapture string = "uri_capture"
)

// GetKongUpstreamPolicyForServices scans all Services in the group to see if their KongUpstreamPolicy is consistent
// and returns a non-nil KongUpstreamPolicy if it is.
//
// We require either:
// - all the Services to be configured with the same KongUpstreamPolicy.
// - none of the Services to be configured with a KongUpstreamPolicy.
//
// If the KongUpstreamPolicy configuration is inconsistent or a configured KongUpstreamPolicy cannot be fetched from
// the store, an error is returned.
func GetKongUpstreamPolicyForServices(s store.Storer, servicesGroup []*corev1.Service) (*configurationv1beta1.KongUpstreamPolicy, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If there's more than one group, then there are services with different KongUpstreamPolicy configurations.

// If there's one group (must be at least one, since we checked len(servicesGroup) == 0 above), then
// there's either one KongUpstreamPolicy for all services, or none.

// TranslateKongUpstreamPolicy translates KongUpstreamPolicySpec to kong.Upstream. It makes assumption that
// KongUpstreamPolicySpec has been validated on the API level.
func TranslateKongUpstreamPolicy(policy configurationv1beta1.KongUpstreamPolicySpec) *kong.Upstream {
	_ = "STUB: not implemented"
	return nil
}

func translateHashOn(hashOn *configurationv1beta1.KongUpstreamHash) *string {
	_ = "STUB: not implemented"
	return nil
}

// CRD validations will ensure only one of hashOn fields can be set, therefore
// the order in which we check these doesn't matter.

func translateHashOnHeader(hashOn *configurationv1beta1.KongUpstreamHash) *string {
	_ = "STUB: not implemented"
	return nil
}

func translateHashOnCookie(hashOn, hashOnFallback *configurationv1beta1.KongUpstreamHash) *string {
	_ = "STUB: not implemented"
	return nil
}

// This should not happen as this should be prevented by the CRD validation.

func translateHashOnQueryArg(hashOn *configurationv1beta1.KongUpstreamHash) *string {
	_ = "STUB: not implemented"
	return nil
}

func translateHashOnURICapture(hashOn *configurationv1beta1.KongUpstreamHash) *string {
	_ = "STUB: not implemented"
	return nil
}

func translateHashOnCookiePath(hashOn, hashOnFallback *configurationv1beta1.KongUpstreamHash) *string {
	_ = "STUB: not implemented"
	return nil
}

// This should not happen as this should be prevented by the CRD validation.

func translateHealthchecks(healthchecks *configurationv1beta1.KongUpstreamHealthcheck) *kong.Healthcheck {
	_ = "STUB: not implemented"
	return nil
}

func translateActiveHealthcheck(healthcheck *configurationv1beta1.KongUpstreamActiveHealthcheck) *kong.ActiveHealthcheck {
	_ = "STUB: not implemented"
	return nil
}

func translatePassiveHealthcheck(healthcheck *configurationv1beta1.KongUpstreamPassiveHealthcheck) *kong.PassiveHealthcheck {
	_ = "STUB: not implemented"
	return nil
}

func translateThreshold(threshold *int) *float64 { _ = "STUB: not implemented"; return nil }

func translateHealthy(healthy *configurationv1beta1.KongUpstreamHealthcheckHealthy) *kong.Healthy {
	_ = "STUB: not implemented"
	return nil
}

func translateUnhealthy(unhealthy *configurationv1beta1.KongUpstreamHealthcheckUnhealthy) *kong.Unhealthy {
	_ = "STUB: not implemented"
	return nil
}

func translateHTTPStatuses(statuses []configurationv1beta1.HTTPStatus) []int {
	_ = "STUB: not implemented"
	return nil
}

// Using lo.Map only in case healthy.HTTPStatuses is not nil, because lo.Map creates a non-nil slice even
// if the input slice is nil.

func translateStickySessionsCookie(stickySessions *configurationv1beta1.KongUpstreamStickySessions) *string {
	_ = "STUB: not implemented"
	return nil
}

func translateStickySessionsCookiePath(stickySessions *configurationv1beta1.KongUpstreamStickySessions) *string {
	_ = "STUB: not implemented"
	return nil
}
