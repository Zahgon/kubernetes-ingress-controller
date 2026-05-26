package helpers

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	gatewayclient "sigs.k8s.io/gateway-api/pkg/client/clientset/versioned"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

const (
	// DefaultGatewayName is the default name for the Gateways created during tests.
	DefaultGatewayName = "kong"
)

// DeployGatewayClass creates a default gatewayClass, accepts a variadic set of options,
// and finally deploys it on the Kubernetes cluster by means of the gateway client given as arg.
func DeployGatewayClass(ctx context.Context, client *gatewayclient.Clientset, gatewayClassName string, opts ...func(*gatewayapi.GatewayClass)) (*gatewayapi.GatewayClass, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// DeployGateway creates a default gateway, accepts a variadic set of options,
// and finally deploys it on the Kubernetes cluster by means of the gateway client given as arg.
func DeployGateway(ctx context.Context, client *gatewayclient.Clientset, namespace, gatewayClassName string, opts ...func(*gatewayapi.Gateway)) (*gatewayapi.Gateway, error) {
	_ = "STUB: not implemented"
	// Create a default gateway with a listener set to port 80 for HTTP traffic.
	return nil, nil
}

// Call all the modifiers passed as args.

// GetGatewayIsLinkedCallback returns a callback that checks if the specific Route (HTTP, TCP, TLS, or UDP)
// is correctly linked to a supported gateway.
func GetGatewayIsLinkedCallback(
	ctx context.Context,
	t *testing.T,
	c *gatewayclient.Clientset,
	protocolType gatewayapi.ProtocolType,
	namespace,
	name string,
) func() bool {
	_ = "STUB: not implemented"
	return nil
}

// gatewayLinkStatusMatches checks if the specific Route (HTTP, TCP, TLS, or UDP)
// is correctly linked to (or unlinked from) a supported gateway. In order to assert
// that the route must be linked to the gateway, or unlinked from the gateway, the
// verifyLinked boolean arg must be set accordingly.
func gatewayLinkStatusMatches(
	ctx context.Context,
	t *testing.T,
	c *gatewayclient.Clientset,
	verifyLinked bool,
	protocolType gatewayapi.ProtocolType,
	namespace, name string,
) bool {
	_ = "STUB: not implemented"
	// gather a fresh copy of the route, given the specific protocol type
	return false
}

func newRouteParentsStatus(parents []gatewayapi.RouteParentStatus) routeParents {
	_ = "STUB: not implemented"
	return *new(routeParents)
}

type routeParents struct {
	parents []gatewayapi.RouteParentStatus
}

func (rp routeParents) check(verifyLinked bool, controllerName string) bool {
	_ = "STUB: not implemented"
	return false
}

// supported Gateway link was found, hence if we want to ensure
// the link existence return true

// supported Gateway link was not found, hence if we want to ensure
// the link existence return false

func GetVerifyProgrammedConditionCallback(t *testing.T,
	c *gatewayclient.Clientset,
	protocolType gatewayapi.ProtocolType,
	namespace, name string,
	expectedStatus metav1.ConditionStatus,
) func() bool {
	_ = "STUB: not implemented"
	return nil
}

func verifyProgrammedConditionStatus(t *testing.T,
	c *gatewayclient.Clientset,
	protocolType gatewayapi.ProtocolType,
	namespace, name string,
	expectedStatus metav1.ConditionStatus,
) bool {
	_ = "STUB: not implemented"

	// gather a fresh copy of the route, given the specific protocol type
	return false
}

func parentStatusContainsProgrammedCondition(
	parentStatuses []gatewayapi.RouteParentStatus,
	controllerName gatewayapi.GatewayController,
	expectedStatus metav1.ConditionStatus,
) bool {
	_ = "STUB: not implemented"
	return false
}

// GetGatewayIsUnlinkedCallback returns a callback that checks if the specific Route (HTTP, TCP, TLS, or UDP)
// is correctly unlinked from a supported gateway.
func GetGatewayIsUnlinkedCallback(
	ctx context.Context,
	t *testing.T,
	c *gatewayclient.Clientset,
	protocolType gatewayapi.ProtocolType,
	namespace,
	name string,
) func() bool {
	_ = "STUB: not implemented"
	return nil
}
