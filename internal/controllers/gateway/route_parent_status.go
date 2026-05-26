package gateway

import (
	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// getParentStatuses creates a parent status map for the provided route given the
// route parent status slice.
func getParentStatuses[routeT gatewayapi.RouteT](
	route routeT, parentStatuses []gatewayapi.RouteParentStatus,
) map[string]*gatewayapi.RouteParentStatus {
	_ = "STUB: not implemented"
	return nil
}

type namespacedNamer interface {
	GetNamespace() string
	GetName() string
	GetSectionName() mo.Option[string]
}

func routeParentStatusKey[routeT gatewayapi.RouteT](
	route routeT, parentRef namespacedNamer,
) string {
	_ = "STUB: not implemented"
	return ""
}

type parentRef struct {
	Namespace   *string
	Name        string
	SectionName *string
}

func (p parentRef) GetName() string { _ = "STUB: not implemented"; return "" }

func (p parentRef) GetNamespace() string { _ = "STUB: not implemented"; return "" }

func (p parentRef) GetSectionName() mo.Option[string] { _ = "STUB: not implemented"; return nil }

// getParentRef serves as glue code to generically get parentRef from either
// gatewayapi.RouteParentStatus or gatewayapi.RouteParentStatus.
func getParentRef(parentStatus gatewayapi.RouteParentStatus) parentRef {
	_ = "STUB: not implemented"
	return *new(parentRef)
}

func getRouteStatusParents[T gatewayapi.RouteT](route T) []gatewayapi.RouteParentStatus {
	_ = "STUB: not implemented"
	return nil
}

func setRouteStatusParents[T gatewayapi.RouteT](route T, parents []gatewayapi.RouteParentStatus) {
	_ = "STUB: not implemented"
	return
}

// parentStatusesForRoute returns route parent statuses for the given route
// and its supported gateways.
// It returns a map of parent statuses and a boolean indicating whether any
// changes were made.
func parentStatusesForRoute[routeT gatewayapi.RouteT](
	route routeT,
	routeParentStatuses []gatewayapi.RouteParentStatus,
	gateways ...supportedGatewayWithCondition,
) (map[string]*gatewayapi.RouteParentStatus, bool) {
	_ = "STUB: not implemented"
	// map the existing parentStatues to avoid duplications
	return nil, false
}

// overlay the parent ref statuses for all new gateway references

// build a new status for the parent Gateway

// if the reference already exists and doesn't require any changes
// then just leave it alone.

// check if the parentRef and controllerName are equal, and whether
// the new condition is present in existing conditions

// otherwise overlay the new status on top the list of parentStatuses

func withSectionName(sectionName string) func(*gatewayapi.RouteParentStatus) {
	_ = "STUB: not implemented"
	return nil
}

func gatewayParentStatusForRoute[routeT gatewayapi.RouteT](
	route routeT,
	parentGateway supportedGatewayWithCondition,
	opts ...func(*gatewayapi.RouteParentStatus),
) *gatewayapi.RouteParentStatus {
	_ = "STUB: not implemented"
	return nil
}

func initializeParentStatusesWithProgrammedCondition[routeT gatewayapi.RouteT](
	route routeT,
	parentStatuses map[string]*gatewayapi.RouteParentStatus,
) bool {
	_ = "STUB: not implemented"
	// do not update the condition if a "Programmed" condition is already present.
	return false
}
