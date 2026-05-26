package gateway

import (
	"context"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Gateway Utilities
// -----------------------------------------------------------------------------

const (
	// maxConds is the maximum number of status conditions a Gateway can have at one time.
	maxConds = 8
)

// setGatewayCondition sets the condition with specified type in gateway status
// to expected condition in newCondition.
// if the gateway status does not contain a condition with that type, add one more condition.
// if the gateway status contains condition(s) with the type, then replace with the new condition.
func setGatewayCondition(gateway *gatewayapi.Gateway, newCondition metav1.Condition) {
	_ = "STUB: not implemented"
	return
}

// isGatewayAccepted returns boolean whether or not the gateway object was accepted
// previously by the gateway controller.
func isGatewayAccepted(gateway *gatewayapi.Gateway) bool { _ = "STUB: not implemented"; return false }

// isGatewayProgrammed returns boolean whether the Programmed condition exists
// for the given Gateway object and if it matches the currently known generation of that object.
func isGatewayProgrammed(gateway *gatewayapi.Gateway) bool { _ = "STUB: not implemented"; return false }

// Warning: this function is used for both GatewayClasses and Gateways.
// The former uses "true" as the value, whereas the latter uses "namespace/service" CSVs for the proxy services.

// isGatewayClassUnmanaged returns boolean if the object is configured
// for unmanaged mode.
func isGatewayClassUnmanaged(anns map[string]string) bool { _ = "STUB: not implemented"; return false }

// isGatewayClassControlled returns boolean if the GatewayClass
// is controlled by this controller and is configured for unmanaged mode.
func isGatewayClassControlled(gatewayClass *gatewayapi.GatewayClass) bool {
	_ = "STUB: not implemented"
	return false
}

// pruneGatewayStatusConds cleans out old status conditions if the Gateway currently has more
// status conditions set than the 8 maximum allowed by the Kubernetes API.
func pruneGatewayStatusConds(gateway *gatewayapi.Gateway) *gatewayapi.Gateway {
	_ = "STUB: not implemented"
	return nil
}

// reconcileGatewaysIfClassMatches is a filter function to convert a list of gateways into a list
// of reconciliation requests for those gateways based on which match the given class.
func reconcileGatewaysIfClassMatches(gatewayClass client.Object, gateways []gatewayapi.Gateway) (recs []reconcile.Request) {
	_ = "STUB: not implemented"
	return nil
}

// list namespaced names of secrets referred by the gateway.
func listSecretNamesReferredByGateway(gateway *gatewayapi.Gateway) map[k8stypes.NamespacedName]struct{} {
	_ = "STUB: not implemented"
	return nil
}

// extractListenerSpecFromGateway returns the spec of the listener with the given name.
// returns nil if the listener with given name is not found.
func extractListenerSpecFromGateway(gateway *gatewayapi.Gateway, listenerName gatewayapi.SectionName) *gatewayapi.Listener {
	_ = "STUB: not implemented"
	return nil
}

type (
	protocolPortMap map[gatewayapi.ProtocolType]map[gatewayapi.PortNumber]bool
	portProtocolMap map[gatewayapi.PortNumber]gatewayapi.ProtocolType
	portHostnameMap map[gatewayapi.PortNumber]map[gatewayapi.Hostname]bool
)

func buildKongPortMap(listens []gatewayapi.Listener) protocolPortMap {
	_ = "STUB: not implemented"
	return *new(protocolPortMap)
}

// initializeListenerMaps takes a Gateway and builds indices used in status updates and conflict detection. It returns
// empty maps from port to protocol to listener name and from port to hostnames, and a populated map from listener name
// to attached route count from their status.
func initializeListenerMaps(gateway *gatewayapi.Gateway) (
	portProtocolMap,
	portHostnameMap,
) {
	_ = "STUB: not implemented"
	return *new(portProtocolMap), *new(portHostnameMap)
}

func canSharePort(requested, existing gatewayapi.ProtocolType) bool {
	_ = "STUB: not implemented"

	// TCP and UDP listeners must always use unique ports
	return false
}

// HTTPS and TLS Listeners can share ports with others of their type or the other TLS type
// note that this is not actually possible in Kong: TLS is a stream listen and HTTPS is an http listen
// however, this section implements the spec ignoring Kong's reality

// HTTP Listeners can share ports with others of the same protocol only

func getListenerStatus(
	ctx context.Context,
	gateway *gatewayapi.Gateway,
	kongListens []gatewayapi.Listener,
	referenceGrants []gatewayapi.ReferenceGrant,
	client client.Client,
) ([]gatewayapi.ListenerStatus, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// TODO we should check transition time rather than always nowing, which we do throughout the below
// https://github.com/Kong/kubernetes-ingress-controller/issues/2556

// If the listener uses TLS, we need to ensure that the gateway is granted to reference
// all the secrets it references

// if the certificate is in the same namespace of the gateway, no ReferenceGrant is needed

// get the result of the certificate reference. If the returned reason is not successful, the loop
// must be broken because the secret reference isn't granted

// only secrets are supported as certificate references

// if the resolvedRefs condition is not successful, append the resolvedRefs condition failed with the proper reason

// unoccupied ports are free game

// shareable ports determine conflicts by hostname
// Each Listener within the group specifies a Hostname that is unique within the group.
// As a special case, one Listener within a group may omit Hostname, in which case this Listener
// matches when no other Listener matches.

// TODO this only checks if a hostname is already used on a specific port, which is what the Gateway
// spec requires. However, Kong does not actually implement HTTP route separation by port: Kong serves
// all HTTP routes on all HTTP ports. Effectively, if you add an HTTP(S) Listener with hostname
// example.com on port 8000, and your Kong instance has a proxy_listen with both port 8000 and 8200,
// you have also added a phantom Listener for hostname example.com and port 8200, because Kong will
// serve the route on both. See https://github.com/Kong/kubernetes-ingress-controller/issues/2606

// independent of conflict detection. for example, two TCP Listeners both requesting the same port that Kong
// does not provide should be both Conflicted and Detached

// finalize adding any general conditions
// TODO these (and really the others too) do not account for the conditions maybe having already been present
// we simply generate them from scratch each time and mark the current generation the observed generation,
// whereas we should preserve the original observed generation
// https://github.com/Kong/kubernetes-ingress-controller/issues/2556

// if we've gotten this far with no conditions, the listener is good to go

// Any conditions we added above will prevent the Listener from becoming programmed.

// If the we did not set the "Accepted" status of the listener previously,
// which means that there are no conflicts, we set `Accepted` condition to true.
// (while the listener can have other problems to prevent it being programmed)

// consistent sort statuses to allow equality comparisons

// any conflict applies to all listeners sharing the conflicted resource (see
// https://github.com/Kong/kubernetes-ingress-controller/pull/2555#issuecomment-1154579046 for discussion)
// if we encountered conflicts, we must strip the ready status we originally set

// there's no filter for protocols that don't use Hostname, but this won't be populated from earlier for those

// shut up linter, there's a default

// consistent sort statuses to allow equality comparisons

// getReferenceGrantConditionReason gets a certRef belonging to a specific listener and a slice of referenceGrants.
func getReferenceGrantConditionReason(
	gatewayNamespace string,
	certRef gatewayapi.SecretObjectReference,
	referenceGrants []gatewayapi.ReferenceGrant,
) string {
	_ = "STUB: not implemented"
	// no need to have this reference granted
	return ""
}

// the grant must exist in the same namespace of the referenced resource

// we are interested only in grants for gateways that want to reference secrets

// if all the above conditions are satisfied, and the name of the referenced secret matches
// the granted resource name, then return a reason "ResolvedRefs"

// if no grants have been found for the reference, return an "InvalidCertificateRef" reason

// -----------------------------------------------------------------------------
// Gateway Utils - Watch Predicate Helpers
// -----------------------------------------------------------------------------

// isGatewayClassEventInClass produces a boolean whether or not a given event which contains
// one or more GatewayClass objects is supported by this controller according to those
// objects ControllerName.
func isGatewayClassEventInClass(log logr.Logger, watchEvent any) bool {
	_ = "STUB: not implemented"
	return false
}

// getListenerSupportedRouteKinds determines what RouteGroupKinds are supported by the Listener.
// If no AllowedRoutes.Kinds are specified for the Listener, the supported RouteGroupKind is derived directly
// from the Listener's Protocol.
// Otherwise, user specified AllowedRoutes.Kinds are used, filtered by the global Gateway supported kinds.
func getListenerSupportedRouteKinds(l gatewayapi.Listener) ([]gatewayapi.RouteGroupKind, gatewayapi.ListenerConditionReason) {
	_ = "STUB: not implemented"
	return nil, *new(gatewayapi.ListenerConditionReason)
}

func isTLSSecretValid(secret *corev1.Secret) bool { _ = "STUB: not implemented"; return false }

// routeAcceptedByGateways finds all the Gateways the route has been accepted by
// and returns them in the form of a NamespacedName slice.
func routeAcceptedByGateways(route *gatewayapi.HTTPRoute,
) []k8stypes.NamespacedName {
	_ = "STUB: not implemented"
	return nil
}

// getAttachedRoutesForListener returns the number of all the routes that are attached
// to the provided Gateway.
//
// NOTE: At this point we take into account HTTPRoutes only, as they are the
// only routes in GA.
func getAttachedRoutesForListener(ctx context.Context, mgrc client.Client, gateway gatewayapi.Gateway, listenerIndex int) (int32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// GatewayReconciler will determine the change of ListenerStatus to decide whether to update Gateway.status.
// When Gateway.spec.listeners has many entries (greater than 10 and has a certain relationship with the number of HTTPRoutes),
// GatewayReconciler will fall into a loop and cannot converge to a stable state (updating status
// will trigger a new gateway reconciler event, and the new round of reconcile will always find differences).
// The reason here is that when using reflect.DeepEqual to compare two slice structs,
// the order of elements will affect the result, and Gateway.status.listeners[].conditions[].lastTransitionTime
// will always be assigned the current time in each round of reconcile, which should be excluded.
func isEqualListenersStatus(a, b []gatewayapi.ListenerStatus) bool {
	_ = "STUB: not implemented"
	return false
}

func prepareListenersStatusForDeepEqual(ls []gatewayapi.ListenerStatus, t metav1.Time) []gatewayapi.ListenerStatus {
	_ = "STUB: not implemented"
	return nil
}
