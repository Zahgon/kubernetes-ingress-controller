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
// CoreV1 Secret - Reconciler
// -----------------------------------------------------------------------------

const (
	CACertLabelKey = "konghq.com/ca-cert"
)

// CoreV1SecretReconciler reconciles Secret resources.
type CoreV1SecretReconciler struct {
	client.Client

	Log              logr.Logger
	Scheme           *runtime.Scheme
	DataplaneClient  controllers.DataPlane
	CacheSyncTimeout time.Duration

	ReferenceIndexers ctrlref.CacheIndexers
	LabelSelector     string
}

var _ controllers.Reconciler = &CoreV1SecretReconciler{}

// SetupWithManager sets up the controller with the Manager.
func (r *CoreV1SecretReconciler) SetupWithManager(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

// we should always try to delete secrets in caches when they are deleted in cluster.

// SetLogger sets the logger.
func (r *CoreV1SecretReconciler) SetLogger(l logr.Logger) {
	_ = "STUB: not implemented"

	// shouldReconcileSecret is the filter function to judge whether the secret should be reconciled
	// and stored in cache of the controller. It returns true for the secret should be reconciled when:
	// - the secret has label: konghq.com/ca-cert:true
	// - or the secret is referred by objects we care (service, ingress, gateway, ...)
	return
}

func (r *CoreV1SecretReconciler) shouldReconcileSecret(obj client.Object) bool {
	_ = "STUB: not implemented"
	return false
}

// +kubebuilder:rbac:groups="",resources=secrets,verbs=list;watch

// Reconcile processes the watched objects.
func (r *CoreV1SecretReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = "STUB: not implemented"
	return *new(ctrl.Result), nil
}

// get the relevant object

// clean the object up if it's being deleted

// wait until the object is no longer present in the cache

// update the kong Admin API with the changes
