package configuration

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	netv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"

	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"
	incubatorv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/incubator/v1alpha1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// maxNAncestors is the maximum number of ancestors that can be stored in the KongUpstreamPolicy status.
// This is a limitation of the Gateway API.
const maxNAncestors = 16

// upstreamPolicyAncestorKind represents kind of KongUpstreamPolicy ancestor (Service or KongServiceFacade).
type upstreamPolicyAncestorKind string

const (
	upstreamPolicyAncestorKindService           upstreamPolicyAncestorKind = "Service"
	upstreamPolicyAncestorKindKongServiceFacade upstreamPolicyAncestorKind = "KongServiceFacade"
)

// ancestorStatus represents the status of an ancestor (Service or KongServiceFacade).
// A collection of all ancestors' statuses is used to build the KongUpstreamPolicy status.
type ancestorStatus struct {
	namespacedName      k8stypes.NamespacedName
	ancestorKind        upstreamPolicyAncestorKind
	acceptedCondition   metav1.Condition
	programmedCondition metav1.Condition
	creationTimestamp   metav1.Time
}

// serviceKey is used as a key for indexing Services by "namespace/name".
type serviceKey string

// servicesSet is a set of serviceKeys.
type servicesSet map[serviceKey]struct{}

// enforceKongUpstreamPolicyStatus gets a list of services (ancestors) along with their desired status and enforce them
// in the KongUpstreamPolicy status.
func (r *KongUpstreamPolicyReconciler) enforceKongUpstreamPolicyStatus(
	ctx context.Context,
	oldPolicy *configurationv1beta1.KongUpstreamPolicy,
) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// Get all objects (Services and KongServiceFacades) that reference this KongUpstreamPolicy.

// Build the status for each ancestor.

// Build the desired KongUpstreamPolicy status.

// If the status is not updated, we don't need to patch the KongUpstreamPolicy.

// getServicesReferencingUpstreamPolicy fetches services referencing a KongUpstreamPolicy.
func (r *KongUpstreamPolicyReconciler) getServicesReferencingUpstreamPolicy(
	ctx context.Context,
	upstreamPolicyNN k8stypes.NamespacedName,
) ([]corev1.Service, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// getIngressesReferencingService fetches all Ingresses using a Service as its backend.
func (r *KongUpstreamPolicyReconciler) getIngressesReferencingService(
	ctx context.Context,
	serviceNN k8stypes.NamespacedName,
) ([]netv1.Ingress, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// getHTTPRoutesReferencingService fetches all HTTPRoutes using a service as its backend.
func (r *KongUpstreamPolicyReconciler) getHTTPRoutesReferencingService(
	ctx context.Context,
	serviceNN k8stypes.NamespacedName,
) ([]gatewayapi.HTTPRoute, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// getHTTPRoutesReferencingServiceFacade fetches all HTTPRoutes using a KongServiceFacade as its backend.
func (r *KongUpstreamPolicyReconciler) getHTTPRoutesReferencingServiceFacade(
	ctx context.Context,
	serviceFacadeNN k8stypes.NamespacedName,
) ([]gatewayapi.HTTPRoute, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// maybeGetServiceFacadesReferencingUpstreamPolicy returns a list of KongServiceFacades that reference the given KongUpstreamPolicy.
// Skips the lookup if KongServiceFacade is not enabled.
func (r *KongUpstreamPolicyReconciler) maybeGetServiceFacadesReferencingUpstreamPolicy(
	ctx context.Context,
	upstreamPolicyNN k8stypes.NamespacedName,
) ([]incubatorv1alpha1.KongServiceFacade, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// KongServiceFacade is not enabled, so we don't need to check for it.

// upstreamPolicyUsedByBackendsOfMatchingClass returns true is the KongUpstreamPolicy is referenced in
// Services or KongServiceFacades that are used in backends of recociled Ingress or HTTPRoute.
// If it returns false, the reconciliation is terminated and the controller will not update its status and put it into storage
// because the KongUpstreamPolicy will not be translated into Kong configuration in such situation.
// This is implemented to prevent races on updating the status of KongUpstreamPolicy.
// Ref: https://github.com/Kong/kubernetes-ingress-controller/issues/6270.
func (r *KongUpstreamPolicyReconciler) upstreamPolicyUsedByBackendsOfMatchingClass(
	ctx context.Context,
	upstreamPolicyNN k8stypes.NamespacedName,
	isDefaultIngressClass bool,
) (bool, error) {
	_ = "STUB: not implemented"
	// Fetch Services and ServiceFacades.
	return false, nil
}

// Check if Ingresses use services referencing reconciled KongUpstreamPolicy as backend.

// Check if HTTPRoutes use services/KongServiceFacades referencing reconciled KongUpstreamPolicy as backend.

//nolint:contextcheck

//nolint:contextcheck

// If no Ingress or HTTPRoute satisfied, return false.

// isRouteAttachedToReconciledGateway returns true if HTTPRoute is attached to any reconciled gateway.
func (r *KongUpstreamPolicyReconciler) isRouteAttachedToReconciledGateway(httpRoute *gatewayapi.HTTPRoute) bool {
	_ = "STUB: not implemented"
	return false
}

// buildAncestorsStatus creates a list of services with their conditions associated.
func (r *KongUpstreamPolicyReconciler) buildAncestorsStatus(
	ctx context.Context,
	services []corev1.Service,
	serviceFacades []incubatorv1alpha1.KongServiceFacade,
) ([]ancestorStatus, error) {
	_ = "STUB: not implemented"
	// Check if any Services have conflicts. We do not verify conflicts for KongServiceFacades as there's
	// no scenario in which they would have one.
	return nil, nil
}

// Prepare conditions.

// Build the status for each ancestor (Services and KongServiceFacades).

// If the Service is conflicted, we change both conditions to False.

// If the Service is not configured, we change it to False.

// If the KongServiceFacade is not configured, we change it to False.

// getConflictedServices returns a set of services that have conflicts.
func (r *KongUpstreamPolicyReconciler) getConflictedServices(ctx context.Context, services []corev1.Service) (servicesSet, error) {
	_ = "STUB: not implemented"
	// return directly when HTTPRoute is not enabled, as it only check conflicted services in HTTPRoute backends only.
	return *new(servicesSet), nil
}

// Prepare a mapping for efficient lookups if a Service uses this KongUpstreamPolicy.

// We fetch all the HTTPRoutes that reference this service.

// httpRouteHasUpstreamPolicyConflictedBackendRefsWithService checks if there's any HTTPRoute's rule that uses multiple backendRefs
// AND they're not all using the same KongUpstreamPolicy.
// If so, that means that we have a conflict because we cannot apply multiple KongUpstreamPolicy to the same Kong Service.
func httpRouteHasUpstreamPolicyConflictedBackendRefsWithService(
	httpRoute gatewayapi.HTTPRoute,
	upstreamPolicyServices servicesSet,
	serviceKey serviceKey,
) bool {
	_ = "STUB: not implemented"
	return false
}

// If the serviceRef is not in the upstreamPolicyServices, it means it doesn't use this KongUpstreamPolicy.

// getAllBackendRefsUsedWithService returns HTTPRoute's backendRefs that use the given service (excluding the given service).
func getAllBackendRefsUsedWithService(httpRoute gatewayapi.HTTPRoute, serviceKey serviceKey) []gatewayapi.HTTPBackendRef {
	_ = "STUB: not implemented"
	return nil
}

// We will look for a backendRef that matches the given service and keep its index if found.

// We found a backendRef that matches the given service, no need to look further.

// We found a backendRef that matches the given service. We will keep all the backendRefs that are together
// with this backendRef in the rule.

// We do not keep the reference to rule.BackendRefs, but copy it.
// We do not keep the reference to rule.BackendRefs, but copy it.

// buildPolicyStatus builds the KongUpstreamPolicy status from the ancestors' statuses.
// It ensures that the number of ancestors is not greater than the maximum allowed by the Gateway API
// and that the oldest ancestors are kept.
func (r *KongUpstreamPolicyReconciler) buildPolicyStatus(
	upstreamPolicyNN k8stypes.NamespacedName,
	ancestorsStatus []ancestorStatus,
) (gatewayapi.PolicyStatus, error) {
	_ = "STUB: not implemented"
	// Sort the ancestors by creation timestamp and keep only the oldest ones.
	// If multiple ancestors have the same creation timestamp, sort by kind, namespace and name.
	return *new(gatewayapi.PolicyStatus), nil
}

// Populate the KongUpstreamPolicy status with the ancestors' statuses.

func ancestorRef(nn k8stypes.NamespacedName, kind upstreamPolicyAncestorKind) (gatewayapi.ParentReference, error) {
	_ = "STUB: not implemented"
	return *new(gatewayapi.ParentReference), nil
}

func isPolicyStatusUpdated(oldStatus, newStatus gatewayapi.PolicyStatus) bool {
	_ = "STUB: not implemented"
	return false
}

func backendRefToServiceRef(routeNamespace string, br gatewayapi.BackendRef) serviceKey {
	_ = "STUB: not implemented"
	return *new(serviceKey)
}

func buildServiceReference(namespace, name string) serviceKey {
	_ = "STUB: not implemented"
	return *new(serviceKey)
}

func isSupportedHTTPRouteBackendRef(br gatewayapi.BackendRef) bool {
	_ = "STUB: not implemented"
	return false
}

// We only support core Services.
// For Group the specification says when it's unspecified (nil or empty string), core API group should be inferred.
// For Kind nil case should never happen as it defaults on the API level to 'Service'. We can safely consider
// nil to be treated as 'Service' if it would happen for any reason.

// backendRefToServiceFacadeRef returns the key of KongServiceFacade in namespace/name format
// if the backendRef points to a ServiceFacade.
func backendRefToServiceFacadeRef(routeNamespace string, br gatewayapi.BackendRef) serviceKey {
	_ = "STUB: not implemented"
	return *new(serviceKey)
}

func backendRefIsServiceFacade(br gatewayapi.BackendRef) bool {
	_ = "STUB: not implemented"
	return false
}
