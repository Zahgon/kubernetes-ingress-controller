package gateway

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
	ctrlref "github.com/kong/kubernetes-ingress-controller/v3/internal/controllers/reference"
)

// -----------------------------------------------------------------------------
// BackendTLSPolicy Controller - BackendTLSPolicyReconciler
// -----------------------------------------------------------------------------

// BackendTLSPolicyReconciler reconciles a BackendTLSPolicy object.
type BackendTLSPolicyReconciler struct {
	client.Client

	Log               logr.Logger
	DataplaneClient   controllers.DataPlane
	CacheSyncTimeout  time.Duration
	ReferenceIndexers ctrlref.CacheIndexers
	// If GatewayNN is set,
	// only resources managed by the specified Gateway are reconciled.
	GatewayNN controllers.OptionalNamespacedName
}

// SetupWithManager sets up the controller with the Manager.
func (r *BackendTLSPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// BackendTLSPolicy Controller - Indexers
// -----------------------------------------------------------------------------

const (
	// backendTLSPolicyValidationCARefConfigMapIndexKey is the index key for BackendTLSPolicy objects by their validation CA configmap reference.
	// The value is the name of the configmap.
	backendTLSPolicyValidationCARefConfigMapIndexKey = "backendtlspolicy-validation-cacertificateref-configmap"
	// backendTLSPolicyValidationCARefSecretIndexKey is the index key for BackendTLSPolicy objects by their validation CA secret reference.
	// The value is the name of the secret.
	backendTLSPolicyValidationCARefSecretIndexKey = "backendtlspolicy-validation-cacertificateref-secret"
	// backendTLSPolicyTargetRefIndexKey is the index key for BackendTLSPolicy objects by their target service reference.
	// The value is the name of the service.
	backendTLSPolicyTargetRefIndexKey = "backendtlspolicy-targetref"
	// httpRouteParentRefIndexKey is the index key for HTTPRoute objects by their parent Gateway reference.
	// The value is the namespace and name of the Gateway.
	httpRouteParentRefIndexKey = "httproute-parentref"
	// httpRouteBackendRefIndexKey is the index key for HTTPRoute objects by their backend service reference.
	// The value is the namespace and name of the Service.
	httpRouteBackendRefIndexKey = "httproute-backendref"
)

// indexBackendTLSPolicyOnTargetRef indexes BackendTLSPolicy objects by their target service reference.
func indexBackendTLSPolicyOnTargetRef(obj client.Object) []string {
	_ = "STUB: not implemented"
	return nil
}

// indexBackendTLSPolicyOnValidationCACertificateConfigMapRef indexes BackendTLSPolicy objects
// by their validation CA Certificate configmap reference.
func indexBackendTLSPolicyOnValidationCACertificateConfigMapRef(obj client.Object) []string {
	_ = "STUB: not implemented"
	return nil
}

// indexBackendTLSPolicyOnValidationCACertificateSecretRef indexes BackendTLSPolicy objects
// by their validation CA Certificate secret reference.
func indexBackendTLSPolicyOnValidationCACertificateSecretRef(obj client.Object) []string {
	_ = "STUB: not implemented"
	return nil
}

// indexHTTPRouteOnParentRef indexes HTTPRoute objects by their parent Gateway references.
func indexHTTPRouteOnParentRef(obj client.Object) []string { _ = "STUB: not implemented"; return nil }

// no need to check group and kind nilness, as they have a default value in case not specified

// indexHTTPRouteOnBackendRef indexes HTTPRoute objects by their backend service references.
func indexHTTPRouteOnBackendRef(obj client.Object) []string { _ = "STUB: not implemented"; return nil }

// no need to check group and kind nilness, as they have a default value in case not specified

// setupIndexers sets up the indexers for the BackendTLSPolicy controller.
func setupBackendTLSPolicyIndices(mgr ctrl.Manager) error { _ = "STUB: not implemented"; return nil }

// -----------------------------------------------------------------------------
// BackendTLSPolicy Controller - Event Handlers
// -----------------------------------------------------------------------------

// listBackendTLSPoliciesForConfigMaps returns the list of BackendTLSPolicies that targets the given ConfigMap.
func (r *BackendTLSPolicyReconciler) listBackendTLSPoliciesForConfigMaps(ctx context.Context, obj client.Object) []reconcile.Request {
	_ = "STUB: not implemented"
	return nil
}

// listBackendTLSPoliciesForConfigMaps returns the list of BackendTLSPolicies that targets the given ConfigMap.
func (r *BackendTLSPolicyReconciler) listBackendTLSPoliciesForSecrets(ctx context.Context, obj client.Object) []reconcile.Request {
	_ = "STUB: not implemented"
	return nil
}

// listBackendTLSPoliciesForServices returns the list of BackendTLSPolicies that targets the given Service.
func (r *BackendTLSPolicyReconciler) listBackendTLSPoliciesForServices(ctx context.Context, obj client.Object) []reconcile.Request {
	_ = "STUB: not implemented"
	return nil
}

// listBackendTLSPoliciesForHTTPRoutes returns the list of BackendTLSPolicies that targets a service which is used as a backend by
// the given HTTPRoute.
func (r *BackendTLSPolicyReconciler) listBackendTLSPoliciesForHTTPRoutes(ctx context.Context, obj client.Object) []reconcile.Request {
	_ = "STUB: not implemented"
	return nil
}

// listBackendTLSPoliciesForGateways returns the list of BackendTLSPolicies that targets a service which is used as a backend by
// HTTPRoutes connected to the given Gateway.
func (r *BackendTLSPolicyReconciler) listBackendTLSPoliciesForGateways(ctx context.Context, obj client.Object) []reconcile.Request {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// BackendTLSPolicy Controller - Reconciliation
// -----------------------------------------------------------------------------

// +kubebuilder:rbac:groups=gateway.networking.k8s.io,resources=httproutes;gateways;gatewayclasses,verbs=get;list;watch
// +kubebuilder:rbac:groups=gateway.networking.k8s.io,resources=backendtlspolicies,verbs=get;list;watch
// +kubebuilder:rbac:groups=gateway.networking.k8s.io,resources=backendtlspolicies/status,verbs=patch;update
// +kubebuilder:rbac:groups="",resources=services;configmaps;secrets,verbs=get;list;watch

// Reconcile processes the watched objects.
func (r *BackendTLSPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = "STUB: not implemented"
	return *new(ctrl.Result), nil
}

// If the policy is accepted, update the policy in the dataplane.

// Update references to ConfigMaps in the dataplane cache.

// Update references to Secrets in the dataplane cache.

// In case the policy is not accepted, ensure it gets deleted from the dataplane cache
