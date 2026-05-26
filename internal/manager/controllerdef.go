package manager

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers/configuration"
	ctrlref "github.com/kong/kubernetes-ingress-controller/v3/internal/controllers/reference"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util/kubernetes/object/status"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// -----------------------------------------------------------------------------
// Controller Manager - Controller Definition Interfaces
// -----------------------------------------------------------------------------

// Controller is a Kubernetes controller that can be plugged into Manager.
type Controller interface {
	SetupWithManager(ctrl.Manager) error
}

// ControllerDef is a specification of a Controller that can be conditionally registered with Manager.
type ControllerDef struct {
	Enabled    bool
	Controller Controller
}

// Name returns a human-readable name of the controller.
func (c *ControllerDef) Name() string { _ = "STUB: not implemented"; return "" }

// MaybeSetupWithManager runs SetupWithManager on the controller if it is enabled.
func (c *ControllerDef) MaybeSetupWithManager(mgr ctrl.Manager) error {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// Controller Manager - Controller Setup Functions
// -----------------------------------------------------------------------------

func setupControllers(
	ctx context.Context,
	mgr manager.Manager,
	dataplaneClient controllers.DataPlane,
	referenceIndexers ctrlref.CacheIndexers,
	dataplaneAddressFinder *dataplane.AddressFinder,
	udpDataplaneAddressFinder *dataplane.AddressFinder,
	kubernetesStatusQueue *status.Queue,
	c managercfg.Config,
	featureGates managercfg.FeatureGates,
	kongAdminAPIEndpointsNotifier configuration.EndpointsNotifier,
	adminAPIsDiscoverer configuration.AdminAPIsDiscoverer,
) []ControllerDef {
	_ = "STUB: not implemented"
	return nil
}

// ---------------------------------------------------------------------------
// Kong Gateway Admin API Service discovery
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Core API Controllers
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Kong API Controllers
// ---------------------------------------------------------------------------

// TODO https://github.com/Kong/kubernetes-ingress-controller/issues/4578
// StatusQueue:       kubernetesStatusQueue,

// TODO https://github.com/Kong/kubernetes-ingress-controller/issues/4578
// StatusQueue:       kubernetesStatusQueue,

// KongUpstreamPolicy controller.
// When HTTPRoute exists, the controller is enabled to watch HTTPRoutes to set ancestor status of KongUpstreamPolicies.

// KongCustomEntities do not accept entities without `kubernetes.io/ingress.class` annotation
// even the controlled ingress class is the default to avoid putting resources not managed in,.

// ---------------------------------------------------------------------------
// Gateway API Controllers
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Gateway API Controllers - Alpha APIs
// ---------------------------------------------------------------------------

// baseGatewayCRDs returns a slice of base CRDs required for running all the Gateway API controllers.
func baseGatewayCRDs() []schema.GroupVersionResource { _ = "STUB: not implemented"; return nil }
