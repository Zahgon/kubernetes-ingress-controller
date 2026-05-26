package envtest

import (
	"context"
	"testing"

	k8sruntime "k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

type Options struct {
	InstallGatewayCRDs bool
	InstallKongCRDs    bool
}

var DefaultEnvTestOpts = Options{
	InstallGatewayCRDs: true,
	InstallKongCRDs:    true,
}

type OptionModifier func(Options) Options

func WithInstallKongCRDs(install bool) OptionModifier {
	_ = "STUB: not implemented"
	return *new(OptionModifier)
}

func WithInstallGatewayCRDs(install bool) OptionModifier {
	_ = "STUB: not implemented"
	return *new(OptionModifier)
}

// Setup sets up the envtest environment which will be stopped on test cleanup
// using t.Cleanup().
//
// Note: If you want apiserver output on stdout set
// KUBEBUILDER_ATTACH_CONTROL_PLANE_OUTPUT to true when running tests.
func Setup(t *testing.T, scheme *k8sruntime.Scheme, optModifiers ...OptionModifier) *rest.Config {
	_ = "STUB: not implemented"
	return nil
}

// Calling ctrllog.SetLogger to prevent controller-runtime from logging "[controller-runtime] log.SetLogger(...)
// was never called; logs will not be displayed" message along with a stack trace.
// See: https://github.com/kubernetes-sigs/controller-runtime/issues/2622

func installGatewayCRDs(t *testing.T, scheme *k8sruntime.Scheme, cfg *rest.Config) {
	_ = "STUB: not implemented"
	return
}

func installKongCRDs(t *testing.T, scheme *k8sruntime.Scheme, cfg *rest.Config) {
	_ = "STUB: not implemented"
	return
}

func deployIngressClass(ctx context.Context, t *testing.T, name string, client ctrlclient.Client) {
	_ = "STUB: not implemented"
	return
}

// deployGateway deploys a Gateway, GatewayClass, and ingress service for use in tests.
func deployGatewayUsingGatewayClass(ctx context.Context, t *testing.T, client ctrlclient.Client, gwc gatewayapi.GatewayClass) gatewayapi.Gateway {
	_ = "STUB: not implemented"
	return *new(gatewayapi.Gateway)
}

func deployGateway(ctx context.Context, t *testing.T, client ctrlclient.Client) (gatewayapi.Gateway, gatewayapi.GatewayClass) {
	_ = "STUB: not implemented"
	return *new(gatewayapi.Gateway), *new(gatewayapi.GatewayClass)
}
