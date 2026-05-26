package configuration

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
	ctrlref "github.com/kong/kubernetes-ingress-controller/v3/internal/controllers/reference"
)

// -----------------------------------------------------------------------------
// CoreV1 ConfigMap - Reconciler
// -----------------------------------------------------------------------------

// CoreV1ConfigMapReconciler reconciles ConfigMap resources.
type CoreV1ConfigMapReconciler struct {
	client.Client

	Log              logr.Logger
	Scheme           *runtime.Scheme
	DataplaneClient  controllers.DataPlane
	CacheSyncTimeout time.Duration

	ReferenceIndexers ctrlref.CacheIndexers
	LabelSelector     string
}

var _ controllers.Reconciler = &CoreV1ConfigMapReconciler{}

// SetupWithManager sets up the controller with the Manager.
func (r *CoreV1ConfigMapReconciler) SetupWithManager(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

// we should always try to delete configmaps in caches when they are deleted in cluster.

// SetLogger sets the logger.
func (r *CoreV1ConfigMapReconciler) SetLogger(l logr.Logger) {
	_ = "STUB: not implemented"

	// shouldReconcileConfigMap is the filter function to judge whether the ConfigMap should be reconciled
	// and stored in cache of the controller. It returns true for the ConfigMap should be reconciled when
	// the ConfigMap is referred by objects we care (BackendTLSPolicy).
	return
}

func (r *CoreV1ConfigMapReconciler) shouldReconcileConfigMap(obj client.Object) bool {
	_ = "STUB: not implemented"
	return false
}

// +kubebuilder:rbac:groups="",resources=configmaps,verbs=list;watch

// Reconcile processes the watched objects.
func (r *CoreV1ConfigMapReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = "STUB: not implemented"
	return *new(ctrl.Result), nil
}

// get the relevant object

// clean the object up if it's being deleted

// wait until the object is no longer present in the cache

// update the kong Admin API with the changes
