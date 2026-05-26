package configuration

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	discoveryv1 "k8s.io/api/discovery/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
)

// KongAdminAPIServiceReconciler reconciles Kong Admin API Service Endpointslices
// and notifies the provided notifier about those.
type KongAdminAPIServiceReconciler struct {
	client.Client

	// ServiceNN is the service NamespacedName to watch EndpointSlices for.
	ServiceNN        k8stypes.NamespacedName
	Log              logr.Logger
	CacheSyncTimeout time.Duration
	// EndpointsNotifier is used to notify about Admin API endpoints changes.
	// We're going to call this only with endpoints when they change.
	EndpointsNotifier EndpointsNotifier

	Cache               DiscoveredAdminAPIsCache
	AdminAPIsDiscoverer AdminAPIsDiscoverer
}

type DiscoveredAdminAPIsCache map[k8stypes.NamespacedName]sets.Set[adminapi.DiscoveredAdminAPI]

type EndpointsNotifier interface {
	Notify(ctx context.Context, adminAPIs []adminapi.DiscoveredAdminAPI)
}

type AdminAPIsDiscoverer interface {
	AdminAPIsFromEndpointSlice(discoveryv1.EndpointSlice) (
		sets.Set[adminapi.DiscoveredAdminAPI],
		error,
	)
}

var _ controllers.Reconciler = &KongAdminAPIServiceReconciler{}

// SetupWithManager sets up the controller with the Manager.
func (r *KongAdminAPIServiceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

// set the controller name

// In order to get up to date Admin API endpoints in all KIC replicas, we need to
// not require leader election so that AdminAPI controller runs in all replicas
// and notifies about the changes regardless of the leader election status.

// SetLogger sets the logger.
func (r *KongAdminAPIServiceReconciler) SetLogger(l logr.Logger) { _ = "STUB: not implemented"; return }

func (r *KongAdminAPIServiceReconciler) shouldReconcileEndpointSlice(obj client.Object) bool {
	_ = "STUB: not implemented"
	return false
}

// +kubebuilder:rbac:groups="discovery.k8s.io",resources=endpointslices,verbs=get;list;watch

// Reconcile processes the watched objects.
func (r *KongAdminAPIServiceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = "STUB: not implemented"
	return *new(ctrl.Result), nil
}

// If we have an entry for this EndpointSlice, remove it and notify about the change.

// If we have an entry for this EndpointSlice, remove it and notify about the change.

// If we don't have an entry for this EndpointSlice then save it and notify
// about the change.

// We do have an entry for this EndpointSlice.
// If the address set is the same, do nothing.
// If the address set has changed, update the cache and send a notification.

// No change, don't notify

func (r *KongAdminAPIServiceReconciler) notify(ctx context.Context) {
	_ = "STUB: not implemented"
	return
}

func flattenDiscoveredAdminAPIs(cache DiscoveredAdminAPIsCache) []adminapi.DiscoveredAdminAPI {
	_ = "STUB: not implemented"
	return nil
}
