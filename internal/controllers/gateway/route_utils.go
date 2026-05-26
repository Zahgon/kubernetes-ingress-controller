package gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-logr/logr"
	"github.com/samber/mo"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// -----------------------------------------------------------------------------
// Route Utilities
// -----------------------------------------------------------------------------

const (
	ConditionTypeProgrammed                                            = "Programmed"
	ConditionReasonProgrammedUnknown   gatewayapi.RouteConditionReason = "Unknown"
	ConditionReasonConfiguredInGateway gatewayapi.RouteConditionReason = "ConfiguredInGateway"
	ConditionReasonTranslationError    gatewayapi.RouteConditionReason = "TranslationError"
)

var (
	ErrNoMatchingListenerHostname = fmt.Errorf("no matching hostnames in listener")
	ErrNoSupportedGateway         = fmt.Errorf("no supported gateway found for route")
)

// supportedGatewayWithCondition is a struct that wraps a gateway and some further info
// such as the condition Status condition Accepted of the gateway and the listenerName.
type supportedGatewayWithCondition struct {
	gateway      *gatewayapi.Gateway
	condition    metav1.Condition
	listenerName string
}

func (g supportedGatewayWithCondition) GetName() string { _ = "STUB: not implemented"; return "" }

func (g supportedGatewayWithCondition) GetNamespace() string { _ = "STUB: not implemented"; return "" }

func (g supportedGatewayWithCondition) GetSectionName() mo.Option[string] {
	_ = "STUB: not implemented"
	return nil
}

// parentRefsForRoute provides a list of the parentRefs given a Gateway APIs route object
// (e.g. HTTPRoute, TCPRoute, e.t.c.) which refer to the Gateway resource(s) which manage it.
func parentRefsForRoute[T gatewayapi.RouteT](route T) ([]gatewayapi.ParentReference, error) {
	_ = "STUB: not implemented"
	// Note: Ideally we wouldn't have to do this but it's hard to juggle around types
	// and support ParentReference and gatewayapi.ParentReference
	// at the same time so we just copy v1alpha2 refs to a new v1beta1 slice.
	return nil, nil
}

// getSupportedGatewayForRoute will retrieve the Gateway and GatewayClass object for any
// Gateway APIs route object (e.g. HTTPRoute, TCPRoute, e.t.c.) from the provided cached
// client if they match this controller. If there are no gateways present for this route
// OR the present gateways are references to missing objects, this will return a unsupportedGW error.
//
// There is a parameter `specifiedGW` here, which is used to specific the gateway.
func getSupportedGatewayForRoute[T gatewayapi.RouteT](
	ctx context.Context, logger logr.Logger, mgrc client.Client, route T, specifiedGW controllers.OptionalNamespacedName,
) ([]supportedGatewayWithCondition, error) {
	_ = "STUB: not implemented"
	// gather the parentrefs for this route object
	return nil, nil
}

// search each parentRef to see if this controller is one of the supported ones

// gather the namespace/name for the gateway

// TODO: need namespace restrictions implementation done before
// merging this, need to filter out objects with a disallowed NS.
// https://github.com/Kong/kubernetes-ingress-controller/issues/2080

// If the flag `--gateway-to-reconcile` is set, KIC will only reconcile the specified gateway.
// https://github.com/Kong/kubernetes-ingress-controller/issues/5322

// pull the Gateway object from the cached client

// if a configured gateway is not found it's still possible
// that there's another gateway, so keep searching through the list.

// pull the GatewayClass for the Gateway object from the cached client

// if a configured gatewayClass is not found it's still possible
// that there's another properly configured gateway in the parentRefs,
// so keep searching through the list.

// If the GatewayClass does not match this controller then skip it

// Otherwise we're all set and this controller should reconcile this route.

// Set to true if there exists a listener which wasn't filtered by:
// - AlowedRoutes
// - listener name matching
// - listener status checks
// - listener and route type checks

// Set to true if ParentRef specified a hostname and it matches route's hostnames.

// Set to true if ParentRef specifies a Port and a listener matches that Port.

// Check if the route matches listener's AllowedRoutes.

// Check the listeners statuses:
// - Check if a listener status exists with a matching type (via SupportedKinds).
// - Check if it matches the requested listener by name (if specified).

//nolint:revive

//nolint:revive

// Check if listener name matches.

// Perform the port matching as described in GEP-957.

// This ParentRef has a port specified and it's different
// than current listener's port.

// Check if listener protocol matches

// We failed to match a listener with this route

// This will also catch a case of not matching listener/section name.

// If there is no matchingHostname, the gateway Status Condition Accepted
// must be set to False with reason NoMatchingListenerHostname

// If ParentRef specified listener names but none of the listeners matches the name,
// the gateway Status Condition Accepted must be set to False with reason RouteReasonNoMatchingParent.

// If ParentRef specified a Port but none of the listeners matched, the gateway Status
// Condition Accepted must be set to False with reason NoMatchingListenerPort

func routeHostnamesIntersectsWithListenerHostname[T gatewayapi.RouteT](route T, listener gatewayapi.Listener) bool {
	_ = "STUB: not implemented"
	return false
}

func routeTypeMatchesListenerType[T gatewayapi.RouteT](route T, listener gatewayapi.Listener) bool {
	_ = "STUB: not implemented"
	return false
}

// HTTPRoutes support Terminate only
// Note: this is a guess we are doing as the upstream documentation is unclear at the moment.
// see https://github.com/kubernetes-sigs/gateway-api/issues/1474

// TCPRoutes support Terminate only
// Note: this is a guess we are doing as the upstream documentation is unclear at the moment.
// see https://github.com/kubernetes-sigs/gateway-api/issues/1474

// TLS should not be set in UDP listeners

// TLSRoutes currently support Passthrough only
// Note: this is a guess we are doing as the upstream documentation is unclear at the moment.
// see https://github.com/kubernetes-sigs/gateway-api/issues/1474

// routeMatchesListenerAllowedRoutes checks if the provided route matches the
// criteria defined in listener's AllowedRoutes field.
func routeMatchesListenerAllowedRoutes[T gatewayapi.RouteT](
	ctx context.Context,
	mgrc client.Client,
	route T,
	listener gatewayapi.Listener,
	gatewayNamespace string,
	parentRefNamespace *gatewayapi.Namespace,
) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// Find if the route has a type that's within the listener's supported gatewayapi.

// If parentRef didn't specify the namespace then we check if
// the gateway is from the same namespace as the route

// Otherwise compare routes namespace with parentRef's one.

var (
	errUnsupportedRouteKind          = errors.New("unsupported route kind")
	errUnmatchedListenerName         = errors.New("unmatched listener name")
	errListenerNoProgrammedCondition = errors.New("no Programmed condition found for listener")
	errListenerNotProgrammedYet      = errors.New("listener not programmed yet")
)

// existsMatchingReadyListenerInStatus checks if:
// - If a listener status exists with a matching type (via SupportedKinds).
// - If it matches the requested listener by name (if specified).
// - And finally check if the provided listener is marked as Ready.
func existsMatchingListenerInStatus[T gatewayapi.RouteT](route T, listener gatewayapi.Listener, lss []gatewayapi.ListenerStatus) error {
	_ = "STUB: not implemented"
	return nil

	// Find listener's status...
}

// Find if the route has a type that's within the supported types, listed
// in listener's status.

// The artificially filled in GVK is needed for testing mostly and for
// situations when the object is not coming from the api server.
// Related upstream issue: https://github.com/kubernetes/kubernetes/issues/3030

// Matching Listener's not found.

// Listener(s) found but none with matching supported kinds.

func listenerProgrammedInStatus(listenerName gatewayapi.SectionName, lss []gatewayapi.ListenerStatus) error {
	_ = "STUB: not implemented"
	return nil
}

// Matching Listener's not found.

// "Programmed" condition not found in conditions of listener's conditions.

// "Programmed" condition is not true.

func listenerHostnameIntersectWithRouteHostnames[H gatewayapi.HostnameT](listener gatewayapi.Listener, hostnames []H) bool {
	_ = "STUB: not implemented"
	return false
}

// if the listener has no hostname, all hostnames automatically intersect

// iterate over all the hostnames and check that at least one intersect with the listener hostname

// isListenerHostnameEffective returns true if the listener can specify an effective
// hostname to match hostnames in requests.
// It basically checks if the listener is using any these protocols: HTTP, HTTPS, or TLS.
func isListenerHostnameEffective(listener gatewayapi.Listener) bool {
	_ = "STUB: not implemented"
	return false
}

// filterHostnames accepts a HTTPRoute and returns a version of the same object with only a subset of the
// hostnames, the ones matching with the listeners' hostname.
// it returns an error if the intersection of hostname match in httproute and listeners is empty.
func filterHostnames(gateways []supportedGatewayWithCondition, httpRoute *gatewayapi.HTTPRoute) (*gatewayapi.HTTPRoute, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if no hostnames are specified in the route spec, we use the UNION of all hostnames in supported gateways.
// if any of supported listener has not specified hostname, the hostnames of HTTPRoute remains empty
// to match **ANY** hostname.

// getUnionOfGatewayHostnames returns UNION of hostnames specified in supported gateways.
// the second return value is true if any hostname could be matched in at least one listener
// in supported gateways and listeners, so the `HTTPRoute` could match any hostname.
func getUnionOfGatewayHostnames(gateways []supportedGatewayWithCondition) ([]gatewayapi.Hostname, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// return true if the listener has not specified hostname to match any hostname.

// here we consider ALL listeners that are able to configure a hostname if no listener attached.
// may be changed if there is a conclusion on the upstream discussion about it:
// https://github.com/kubernetes-sigs/gateway-api/discussions/1563

// getMinimumHostnameIntersection returns the minimum intersecting hostname, in the sense that:
//
// - if the listener hostname is empty, return the httpRoute hostname
// - if the listener hostname acts as a wildcard for the httpRoute hostname, return the httpRoute hostname
// - if the httpRoute hostname acts as a wildcard for the listener hostname, return the listener hostname
// - if the httpRoute hostname is the same of the listener hostname, return it
// - if none of the above is true, return an empty string.
func getMinimumHostnameIntersection(gateways []supportedGatewayWithCondition, hostname gatewayapi.Hostname) gatewayapi.Hostname {
	_ = "STUB: not implemented"
	return *new(gatewayapi.Hostname)
}

// if the listenerName is specified and matches the name of the gateway listener proceed

func isRouteAccepted(gateways []supportedGatewayWithCondition) bool {
	_ = "STUB: not implemented"
	return false
}

// isHTTPReferenceGranted checks that the backendRef referenced by the HTTPRoute is granted by a ReferenceGrant.
func isHTTPReferenceGranted(grantSpec gatewayapi.ReferenceGrantSpec, backendRef gatewayapi.HTTPBackendRef, fromNamespace string) bool {
	_ = "STUB: not implemented"
	return false
}

// setRouteParentInStatusForParent checks if the provided route Status, contains
// status for the provided parent and if it does it sets it to the provided
// RouteStatusParent. If it does not then it appends the provided RouteStatusParent
// to provided route's Status.Parents field.
//
// This might come in useful when the caller wants to set only one parent's
// status.
func setRouteParentInStatusForParent[
	routeT gatewayapi.RouteT,
	parentT namespacedNamer,
](
	route routeT,
	routeStatusParent gatewayapi.RouteParentStatus,
	parent parentT,
) {
	_ = "STUB: not implemented"
	return
}

// ensureRoutesParents ensures that the provided RouteStatusParents are updated.
// This function checks if the provided []RouteStatusParents contains a parentRef
// status for the provided status.
// If it doesn't then it adds it to the provided []RouteStatusParents and returns it.
// If it does then it overwrites the provious status for that parent and returns
// the updates []RouteStatusParents.
func ensureRoutesParents[
	parentT namespacedNamer,
](
	routeStatusParents []gatewayapi.RouteParentStatus,
	routeStatusParent gatewayapi.RouteParentStatus,
	parent parentT,
) []gatewayapi.RouteParentStatus {
	_ = "STUB: not implemented"
	return nil
}

func ensureParentsStatusUpdated[
	parentT namespacedNamer,
](
	parentRef gatewayapi.ParentReference,
	parent parentT,
	routeStatusParents []gatewayapi.RouteParentStatus,
	i int,
	routeStatusParent gatewayapi.RouteParentStatus,
) bool {
	_ = "STUB: not implemented"
	return false
}

func isParentRefEqualToParent[
	parentT namespacedNamer,
](
	parentRef gatewayapi.ParentReference,
	parent parentT,
) bool {
	_ = "STUB: not implemented"
	return false
}

// isRouteAcceptedByListener checks the given route is accepted by the
// gateway's listener specified by a proper parentReference.
func isRouteAcceptedByListener[T gatewayapi.RouteT](ctx context.Context,
	mgrc client.Client,
	route T,
	gateway gatewayapi.Gateway,
	listenerIndex int,
	parentRef gatewayapi.ParentReference,
) (bool, error) {
	_ = "STUB: not implemented"
	// Check if the route matches listener's AllowedRoutes.
	return false, nil
}

// Check the listeners statuses:
// - Check if a listener status exists with a matching type (via SupportedKinds).
// - Check if it matches the requested listener by name (if specified).

// return no error here, as we don't care of the reason why this check failed.
//nolint:nilerr

// Check if listener name matches.

// Perform the port matching as described in GEP-957.

// This ParentRef has a port specified and it's different
// than current listener's port.

// ensureGatewayReferenceStatusRemoved uses the ControllerName provided by the Gateway
// implementation to prune status references to Gateways supported by this controller
// in the provided route.
func ensureGatewayReferenceStatusRemoved[routeT gatewayapi.RouteT](
	ctx context.Context, cl client.Client, log logr.Logger, route routeT,
) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// Drop all status references to supported Gateway objects.

// If the new list of statuses is the same length as the old
// nothing has changed and we're all done.

// If the route doesn't have a supported Gateway+GatewayClass associated with
// it it's possible it became orphaned after becoming queued. In either case
// ensure that it's removed from the proxy cache to avoid orphaned data-plane
// configurations.

// The status needed to be updated and it was updated successfully.

func getRouteParentRefs[T gatewayapi.RouteT](route T) []gatewayapi.ParentReference {
	_ = "STUB: not implemented"
	return nil
}
