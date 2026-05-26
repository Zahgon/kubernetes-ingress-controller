package kongstate

import (
	"github.com/kong/go-kong/kong"
	corev1 "k8s.io/api/core/v1"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"
	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"
)

// Upstream is a wrapper around Upstream object in Kong.
type Upstream struct {
	kong.Upstream
	Targets []Target
	// Service this upstream is associated with.
	Service Service
}

func (u *Upstream) overrideHostHeader(anns map[string]string) { _ = "STUB: not implemented"; return }

// overrideByAnnotation modifies the Kong upstream based on annotations
// on the Kubernetes service.
func (u *Upstream) overrideByAnnotation(anns map[string]string) { _ = "STUB: not implemented"; return }

// overrideByKongIngress modifies the Kong upstream based on KongIngresses
// associated with the Kubernetes service.
func (u *Upstream) overrideByKongIngress(kongIngress *configurationv1.KongIngress) {
	_ = "STUB: not implemented"
	return
}

func (u *Upstream) overrideByKongUpstreamPolicy(policy *configurationv1beta1.KongUpstreamPolicy) {
	_ = "STUB: not implemented"
	return
}

// override sets Upstream fields by KongIngress first, then by k8s Service's annotations.
func (u *Upstream) override(
	kongIngress *configurationv1.KongIngress,
	svc *corev1.Service,
) {
	_ = "STUB: not implemented"
	return
}

// If the parent object behind Kong Upstream's is a Gateway API object
// (probably *Route) then check if we're trying to override said Service
// configuration with a KongIngress object and if that's the case then
// skip it since those should not be affected.

// No log needed here as there will be one issued already from Kong's
// Service override. The reason for this is that there is no other
// object in Kubernetes that creates a Kong's Upstream and Kubernetes
// Service will already trigger Kong's Service creation and log issuance.
