package translator

import (
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"

	configurationv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1alpha1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util"
)

func (t *Translator) getUpstreams(serviceMap map[string]kongstate.Service) ([]kongstate.Upstream, map[string]kongstate.Service) {
	_ = "STUB: not implemented"
	return nil, nil
}

// the name of the Upstream for a service must match the service.Host
// as the Gateway's internal DNS resolve mechanisms will fail to properly
// resolve the host otherwise.

// targetMap maps the target's Target field to the Target object. The field represents the string "target" field
// of a Kong target entity. This field is either an IP address or hostname and a port separated by a colon. For
// example: "10.0.0.1:80", "example.com:9000". We use a map because this field must be unique within an upstream,
// and we may need to combine multiple Kubernetes backends into a single target for some configurations--some
// routes may, for example, use the same Service twice or may use two Services with the same selector and same
// endpoints.

// populate all the kong targets for the upstream given all the backends

// gather the Kubernetes service for the backend

// In the case of KongServiceFacade we need to look it up to determine the backing Kubernetes Service.

// determine the port for the backend

// get the new targets for this backend service

// If weights were set for the backend then that weight needs to be
// distributed equally among all the targets.

// Initialize the weight of the target based on the weight of the backend
// which governs that target (and potentially more). If the weight of the
// backend is 0 then this indicates an intention to drop all targets from
// this backend from the load-balancer and is a special situation where
// all derived targets will receive a weight of 0.

// Count non-terminating targets for weight distribution

// If the backend governing this target is not set to a weight of 0,
// distribute weight among non-terminating targets only.

// minimum weight of 1 if weight zero was not specifically set.

// Don't override weight 0 for terminating targets

// Define the upstream including all the newly populated targets
// to load-balance traffic to.

// Populated by populateServices already.

// findPort finds a port matching the specified definition in a Kubernetes Service.
func findPort(svc *corev1.Service, wantPort kongstate.PortDef) (*corev1.ServicePort, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ExternalName Services have no port declaration of their own
// We must assume that the user-requested port is valid and construct a ServicePort from it

func getServiceEndpoints(
	logger logr.Logger,
	s store.Storer,
	svc *corev1.Service,
	servicePort *corev1.ServicePort,
	clusterDomain string,
	enableDrainSupport bool,
) []kongstate.Target {
	_ = "STUB: not implemented"
	return nil
}

// In theory a Service could have multiple port protocols, we need to ensure we gather
// endpoints based on all the protocols the service is configured for. We always check
// for TCP as this is the default protocol for service ports.

// Check if the service is an upstream service through Ingress Class parameters.

// Check all protocols for associated endpoints.

// getIngressClassParametersOrDefault returns the parameters for the current ingress class.
// If the cluster operators have specified a set of parameters explicitly, it returns those.
// Otherwise, it returns a default set of parameters.
func getIngressClassParametersOrDefault(s store.Storer) (configurationv1alpha1.IngressClassParametersSpec, error) {
	_ = "STUB: not implemented"
	return *new(configurationv1alpha1.IngressClassParametersSpec), nil
}

type getEndpointsConfig struct {
	IsSvcUpstream      bool
	ClusterDomain      string
	EnableDrainSupport bool
}

// getEndpoints returns a list of <endpoint ip>:<port> for a given service/target port combination.
// It also checks if the service is an upstream service either by its annotations
// of by IngressClassParameters configuration provided as a flag.
func getEndpoints(
	logger logr.Logger,
	service *corev1.Service,
	port *corev1.ServicePort,
	proto corev1.Protocol,
	getEndpointSlices func(string, string) ([]*discoveryv1.EndpointSlice, error),
	cfg getEndpointsConfig,
) []util.Endpoint {
	_ = "STUB: not implemented"
	return nil
}

// If service is an upstream service...

// ... return its address as the only endpoint.

// ExternalName services

// Avoid duplicated upstream servers when the service contains
// multiple port definitions sharing the same target port.

// Ready indicates that this endpoint is prepared to receive traffic, according to whatever
// system is managing the endpoint. A nil value indicates an unknown state.
// In most cases consumers should interpret this unknown state as ready.
// Field Ready has the same semantic as Endpoints from CoreV1 in Addresses.
// https://kubernetes.io/docs/concepts/services-networking/endpoint-slices/#conditions

// Skip endpoints that are not ready

// Only include terminating endpoints if drain support is enabled

// One address per endpoint is rather expected (allowing multiple is due to historical reasons)
// read more https://github.com/kubernetes/kubernetes/issues/106267#issuecomment-978770401.
// These are all assumed to be fungible and clients may choose to only use the first element.

// Only mark as terminating if drain support is enabled

// targetWeightOrDefault returns the effective value of a target weight pointer. If the pointer is non-nil, it returns
// the pointee. If the pointer is nil, it returns 100, the default Kong target weight. This allows us to sum
// deduplicated targets' weights if one happens to be unset in the controller.
func targetWeightOrDefault(in *int) int { _ = "STUB: not implemented"; return 0 }

func updateTargetMap(targetMap map[string]kongstate.Target, t kongstate.Target) map[string]kongstate.Target {
	_ = "STUB: not implemented"
	// See https://github.com/Kong/kubernetes-ingress-controller/issues/5761:
	// Duplicate targets will appear in configurations that use Services with the same selector, which are used
	// by some rollout systems. We need to deduplicate them while honoring the total weight.
	//
	// Because kongstate.Target is a nested kong.Target and the target IP is also a field named Target, the
	// key names are a bit silly: while fields like t.Weight and t.Upstream resolve fine, t.Target does not, and
	// instead requires t.Target.Target. For consistency, everything below explicitly includes the nested object
	// name, so t.Target.Weight instead of t.Weight.
	return nil
}

// targetsForEndpoints generates kongstate.Target objects for each util.Endpoint provided.
func targetsForEndpoints(endpoints []util.Endpoint) []kongstate.Target {
	_ = "STUB: not implemented"
	return nil
}

// If we have an IPv6 endpoint, we need to surround it with brackets, else the port concat after this will
// treat the port as part of the address.

// Set weight to 0 for terminating endpoints for drain support.
// This allows existing sessions to continue while preventing new traffic.

// listProtocols is a helper function to map out all the in-use corev1.Protocols
// for a service given a corev1.Service object.
//
// TODO: due to historical logic this function defaults to assuming TCP protocol
// is valid for the Service and its endpoints, however we need to follow up
// on this as this is not technically correct and causes waste.
// See: https://github.com/Kong/kubernetes-ingress-controller/issues/1429
func listProtocols(svc *corev1.Service) map[corev1.Protocol]bool {
	_ = "STUB: not implemented"
	return nil
}
