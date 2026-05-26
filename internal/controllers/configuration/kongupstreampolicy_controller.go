package configuration

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util/kubernetes/object/status"
)

// -----------------------------------------------------------------------------
// KongUpstreamPolicy Controller - Reconciler
// -----------------------------------------------------------------------------

// KongUpstreamPolicyReconciler reconciles KongUpstreamPolicy resources.
type KongUpstreamPolicyReconciler struct {
	client.Client

	Log              logr.Logger
	Scheme           *runtime.Scheme
	DataplaneClient  controllers.DataPlane
	CacheSyncTimeout time.Duration
	StatusQueue      *status.Queue

	IngressClassName           string
	DisableIngressClassLookups bool

	// KongServiceFacadeEnabled determines whether the controller should populate the KongUpstreamPolicy's ancestor
	// status for KongServiceFacades.
	KongServiceFacadeEnabled bool
	// HTTPRouteEnabled determines whether the controller should populate the KongUpstreamPolicy's
	// ancestor status for Services used in HTTPRoutes.
	HTTPRouteEnabled bool
}

// SetupWithManager sets up the controller with the Manager.
func (r *KongUpstreamPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

// Watch for Ingress changes to trigger reconciliation for the KongUpstreamPolicies referenced by the Services
// used as backend of the Ingress.

// Watch for HTTPRoute changes to trigger reconciliation for the KongUpstreamPolicies referenced by the Services
// of the HTTPRoute.

// Watch for notifications on the status queue from Services and KongServiceFacades as their status change
// needs to be propagated to the KongUpstreamPolicy's ancestor Programmed status.

func (r *KongUpstreamPolicyReconciler) setupIndices(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// KongUpstreamPolicy Controller - Indexers
// -----------------------------------------------------------------------------

const (
	upstreamPolicyIndexKey               = "upstreamPolicy"
	routeBackendRefServiceNameIndexKey   = "serviceRef"
	routeBackendRefServiceFacadeIndexKey = "serviceFacadeRef"
)

// indexServicesOnUpstreamPolicyAnnotation indexes the services on the annotation konghq.com/upstream-policy.
func indexServicesOnUpstreamPolicyAnnotation(o client.Object) []string {
	_ = "STUB: not implemented"
	return nil
}

// indexIngressesOnBackendServiceName indexes the Ingresses on the backends.
func indexIngressesOnBackendServiceName(o client.Object) []string {
	_ = "STUB: not implemented"
	return nil
}

// indexRoutesOnBackendRefServiceName indexes the HTTPRoutes on the backendReferences.
func indexRoutesOnBackendRefServiceName(o client.Object) []string {
	_ = "STUB: not implemented"
	return nil
}

// indexRoutesOnBackendRefServiceFacadeName indexes the HTTPRoutes on the backendReferences using KongServiceFacades as backends.
func indexRoutesOnBackendRefServiceFacadeName(o client.Object) []string {
	_ = "STUB: not implemented"
	return nil
}

// indexServiceFacadesOnUpstreamPolicyAnnotation indexes the KongServiceFacades on the annotation konghq.com/upstream-policy.
func indexServiceFacadesOnUpstreamPolicyAnnotation(o client.Object) []string {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// KongUpstreamPolicy Controller - Watch Predicates
// -----------------------------------------------------------------------------

// getUpstreamPolicyForObject enqueues a new reconcile request for the KongUpstreamPolicy referenced by an object.
func (r *KongUpstreamPolicyReconciler) getUpstreamPolicyForObject(ctx context.Context, obj client.Object) []reconcile.Request {
	_ = "STUB: not implemented"
	return nil
}

// getUpstreamPoliciesForIngressServices enqueues a new reconcile request for the KongUpstreamPolicies referenced by
// the Services of an Ingress.
func (r *KongUpstreamPolicyReconciler) getUpstreamPoliciesForIngressServices(ctx context.Context, obj client.Object) []reconcile.Request {
	_ = "STUB: not implemented"
	return nil
}

// getUpstreamPoliciesForHTTPRouteServices enqueues a new reconcile request for the KongUpstreamPolicies referenced by
// the Services of an HTTPRoute.
func (r *KongUpstreamPolicyReconciler) getUpstreamPoliciesForHTTPRouteServices(ctx context.Context, obj client.Object) []reconcile.Request {
	_ = "STUB: not implemented"
	return nil
}

// doesObjectReferUpstreamPolicy filters out all the objects not referencing KongUpstreamPolicies.
func doesObjectReferUpstreamPolicy(obj client.Object) bool { _ = "STUB: not implemented"; return false }

// ingressMatchesIngressClass returns a function to judge whether an Ingress matches the ingress class.
// Used in predicate to filter ingresses that should be reconciled by the current controller..
func (r *KongUpstreamPolicyReconciler) ingressMatchesIngressClass() func(obj client.Object) bool {
	_ = "STUB: not implemented"
	return nil
}

// we log this without taking action to support legacy configurations that only set ingressClassName or
// used the class annotation and did not create a corresponding IngressClass. We only need this to determine
// if the IngressClass is default or to configure default settings, and can assume no/no additional defaults
// if none exists.

// -----------------------------------------------------------------------------
// KongUpstreamPolicy Controller - Reconciliation
// -----------------------------------------------------------------------------

// +kubebuilder:rbac:groups=configuration.konghq.com,resources=kongupstreampolicies,verbs=get;list;watch
// +kubebuilder:rbac:groups=configuration.konghq.com,resources=kongupstreampolicies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=gateway.networking.k8s.io,resources=httproutes,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch
// +kubebuilder:rbac:groups=incubator.ingress-controller.konghq.com,resources=kongservicefacades,verbs=get;list;watch

// Reconcile processes the watched objects.
func (r *KongUpstreamPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = "STUB: not implemented"
	return *new(ctrl.Result), nil
}

// get the relevant object

// clean the object up if it's being deleted

// wait until the object is no longer present in the cache

// Do not store the KongUpstreamPolicy into the cache if it is not used by some Service being the backend of Ingress/HTTPRoute
// that matches the ingress class/gateway class of the controller.

// we log this without taking action to support legacy configurations that only set ingressClassName or
// used the class annotation and did not create a corresponding IngressClass. We only need this to determine
// if the IngressClass is default or to configure default settings, and can assume no/no additional defaults
// if none exists.

// enforce the desired KongUpstreamPolicy status

// status update will re-trigger reconciliation

// update the kong Admin API with the changes

// SetLogger sets the logger.
func (r *KongUpstreamPolicyReconciler) SetLogger(l logr.Logger) { _ = "STUB: not implemented"; return }
