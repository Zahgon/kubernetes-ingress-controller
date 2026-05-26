package translator

import (
	corev1 "k8s.io/api/core/v1"
	netv1 "k8s.io/api/networking/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/failures"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

func (t *Translator) ingressRulesFromIngressV1() ingressRules {
	_ = "STUB: not implemented"
	return *new(ingressRules)
}

// anything else is unexpected

// Collect all default backends and TLS SNIs.

// Translate Ingress objects into Kong Services.

// Add a default backend if it exists.

// When such service would overwrite an existing service, merge the routes.

// getDefaultBackendService picks the oldest Ingress with a DefaultBackend defined and returns a Kong Service for it.
func getDefaultBackendService(
	storer store.Storer,
	failuresCollector *failures.ResourceFailuresCollector,
	allDefaultBackends []netv1.Ingress,
	features FeatureFlags,
) (kongstate.Service, bool) {
	_ = "STUB: not implemented"
	// Sort the default backends by creation timestamp, so that the oldest one is picked.
	return *new(kongstate.Service), false
}

// If the default backend is defined as an arbitrary resource, then we need handle it differently.

// Otherwise, the default backend is defined as a Kubernetes Service.

func translateIngressDefaultBackendResource(
	resource *corev1.TypedLocalObjectReference,
	ingress netv1.Ingress,
	route *kongstate.Route,
	storer store.Storer,
	failuresCollector *failures.ResourceFailuresCollector,
	features FeatureFlags,
) (kongstate.Service, bool) {
	_ = "STUB: not implemented"
	return *new(kongstate.Service), false
}

// We do not populate Service's Tags field here because it would get overridden anyway later in the
// Translator pipeline (see ingressRules.generateKongServiceTags).

func translateIngressDefaultBackendService(
	ingress netv1.Ingress,
	route *kongstate.Route,
	failuresCollector *failures.ResourceFailuresCollector,
) (kongstate.Service, bool) {
	_ = "STUB: not implemented"
	return *new(kongstate.Service), false
}

// We do not populate Service's Tags field here because it would get overridden anyway later in the
// Translator pipeline (see ingressRules.generateKongServiceTags).

func translateIngressDefaultBackendRoute(ingress *netv1.Ingress, tags []*string, expressionRoutes bool) *kongstate.Route {
	_ = "STUB: not implemented"
	return nil
}
