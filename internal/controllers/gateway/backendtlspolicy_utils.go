package gateway

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// getBackendTLSPoliciesByHTTPRoute returns the list of BackendTLSPolicies that targets a service
// used as backend by the given HTTPRoute.
func (r *BackendTLSPolicyReconciler) getBackendTLSPoliciesByHTTPRoute(ctx context.Context, httpRoute gatewayapi.HTTPRoute) ([]gatewayapi.BackendTLSPolicy, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// no need to check group and kind nilness, as they have a default value in case not specified

// getBackendTLSPolicyAncestors returns the list of Gateways associated to the given BackendTLSPolicy.
// To retrieve such a list, the following steps are performed:
// 1. Get all the the HTTPRoutes that reference the backends targeted by the policy;
// 2. Find all the parents in the HTTPRoute status that have already properly resolved by KIC and have the resolvedRefs condition set to true.
// 3. Return all the successfully resolved Gateways.
func (r *BackendTLSPolicyReconciler) getBackendTLSPolicyAncestors(ctx context.Context, policy gatewayapi.BackendTLSPolicy) ([]gatewayapi.Gateway, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Check the resolvedRefs condition is set to true to ensure that all the references are properly resolved
// and granted by ReferenceGrants.

// In case the object is not found, we don't want to return an error, but we want to continue.

// setPolicyStatus enforces an ancestorStatus for each Gateway associated to the given policy.
func (r *BackendTLSPolicyReconciler) setPolicyStatus(ctx context.Context, policy gatewayapi.BackendTLSPolicy, gateways []gatewayapi.Gateway, acceptedCondition metav1.Condition) error {
	_ = "STUB: not implemented"
	return nil
}

// First copy all the ancestorstatuses managed by other controllers.

// Sort the Gateways to be consistent across subsequent reconciliation loops.

// Then enforces all the ancestorsStatuses for the Gateways managed by this controller.

// The ancestors are limited to 16, as per the Gateway API specification. in case more Gateways are found, we stop.

func getCompleteAcceptedCondition(ancestors gatewayapi.PolicyAncestorStatus, acceptedCondition metav1.Condition) *metav1.Condition {
	_ = "STUB: not implemented"
	return nil
}

// sortGateways sorts the given slice of Gateway objects by namespace and name.
func sortGateways(gateways []gatewayapi.Gateway, kicAncestors []gatewayapi.PolicyAncestorStatus, policyNamespace string) {
	_ = "STUB: not implemented"
	return
}

// the precedence is on Gateways already set in the policy status.

// then we sort by namespace/name.

// validateBackendTLSPolicy validates the given BackendTLSPolicy and returns the accepted Condition related to the policy.
func (r *BackendTLSPolicyReconciler) validateBackendTLSPolicy(ctx context.Context, policy gatewayapi.BackendTLSPolicy) (acceptedCondition *metav1.Condition, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// No need for default in this switch as if the Kind is different from Secret or ConfigMap, we never get here.

// list namespaced names of configmaps or secrets referred by the gateway.
func listCaCertNamespacedNamesReferredByBackendTLSPolicy(policy *gatewayapi.BackendTLSPolicy, caCertKind gatewayapi.Kind) map[k8stypes.NamespacedName]struct{} {
	_ = "STUB: not implemented"
	return nil
}
