package telemetry

import (
	"github.com/go-logr/logr"
	"github.com/kong/kubernetes-telemetry/pkg/telemetry"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/pkg/telemetry/types"
	"github.com/kong/kubernetes-ingress-controller/v3/pkg/telemetry/workflows"
)

const (
	prefix      = "kic"
	SignalStart = prefix + "-start"
	SignalPing  = prefix + "-ping"
)

type ReportValues struct {
	FeatureGates                   map[string]bool
	MeshDetection                  bool
	PublishServiceNN               k8stypes.NamespacedName
	KonnectSyncEnabled             bool
	GatewayServiceDiscoveryEnabled bool
}

// CreateManager creates telemetry manager using the provided rest.Config.
func CreateManager(
	logger logr.Logger,
	restConfig *rest.Config,
	gatewaysCounter workflows.DiscoveredGatewaysCounter,
	fixedPayload types.Payload,
	reportCfg ReportConfig,
) (telemetry.Manager, error) {
	_ = "STUB: not implemented"
	return *new(telemetry.Manager), nil
}

func createManager(
	k kubernetes.Interface,
	dyn dynamic.Interface,
	cl client.Client,
	gatewaysCounter workflows.DiscoveredGatewaysCounter,
	fixedPayload types.Payload,
	rv ReportValues,
	opts ...telemetry.OptManager,
) (telemetry.Manager, error) {
	_ = "STUB: not implemented"
	return *new(telemetry.Manager), nil
}

// Add identify cluster workflow

// Add cluster state workflow

// Add mesh detect workflow

// Don't fail if an err is no nil, just don't include mesh detection workflow.
// We could probably add conditions around this, so that only the
// part responsible for detecting the mesh that current pod is running
// gets disabled.

// Add state workflow

func featureGatesToTelemetryPayload(featureGates map[string]bool) types.Payload {
	_ = "STUB: not implemented"
	return *new(types.Payload)
}
