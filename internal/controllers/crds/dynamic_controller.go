package crds

import (
	"context"
	"sync"
	"time"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups="apiextensions.k8s.io",resources=customresourcedefinitions,verbs=list;watch

type Controller interface {
	SetupWithManager(mgr ctrl.Manager) error
}

// DynamicCRDController ensures that RequiredCRDs are installed in the cluster and only then sets up its Controller
// that depends on them.
// In case the CRDs are not installed at start-up time, DynamicCRDController will set up a watch for CustomResourceDefinition
// and will dynamically set up its Controller once it detects that all RequiredCRDs are already in place.
type DynamicCRDController struct {
	Log              logr.Logger
	Manager          ctrl.Manager
	CacheSyncTimeout time.Duration
	Controller       Controller
	RequiredCRDs     []schema.GroupVersionResource

	// startControllerOnce ensures that the controller is started only once.
	startControllerOnce sync.Once
}

func (r *DynamicCRDController) SetupWithManager(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *DynamicCRDController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = "STUB: not implemented"
	return *new(ctrl.Result), nil
}

func (r *DynamicCRDController) SetLogger(logger logr.Logger) { _ = "STUB: not implemented"; return }

func (r *DynamicCRDController) allRequiredCRDsInstalled() bool {
	_ = "STUB: not implemented"
	return false
}

func (r *DynamicCRDController) isOneOfRequiredCRDs(obj client.Object) bool {
	_ = "STUB: not implemented"
	return false
}

func (r *DynamicCRDController) setupController(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}
