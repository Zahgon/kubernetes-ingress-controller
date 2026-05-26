package gateway

import (
	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

func IsRouteAttachedToReconciledGatewayPredicate[routeT gatewayapi.RouteT](
	cl client.Client,
	logger logr.Logger,
	gatewayNN controllers.OptionalNamespacedName,
) predicate.Predicate {
	_ = "STUB: not implemented"
	return *new(predicate.Predicate)
}

// we don't need to enqueue from generic

func IsRouteAttachedToReconciledGateway[routeT gatewayapi.RouteT](
	cl client.Client, log logr.Logger, gatewayNN controllers.OptionalNamespacedName, obj client.Object,
) bool {
	_ = "STUB: not implemented"
	return false
}

// If the reconciler has a GatewayNN set, only HTTPRoutes attached to that Gateway are reconciled.

// If the GatewayNN is not set, all HTTPRoutes are reconciled.
// Hence we need to check if the HTTPRoute is attached to a Gateway that is managed by this controller.

// Check the parent gateway if the parentRef points to a gateway that is possible to be controlled by KIC.

func isOrWasRouteAttachedToReconciledGateway[routeT gatewayapi.RouteT](
	cl client.Client, log logr.Logger, gatewayNN controllers.OptionalNamespacedName, e event.UpdateEvent,
) bool {
	_ = "STUB: not implemented"
	return false
}
