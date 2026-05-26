package workflows

import (
	"context"

	"github.com/kong/kubernetes-telemetry/pkg/provider"
	"github.com/kong/kubernetes-telemetry/pkg/telemetry"
	"github.com/kong/kubernetes-telemetry/pkg/types"
)

const GatewayDiscoveryWorkflowName = "gateway_discovery"

// DiscoveredGatewaysCounter is an interface that allows to count currently discovered Gateways.
type DiscoveredGatewaysCounter interface {
	GatewayClientsCount() int
}

func NewGatewayDiscoveryWorkflow(gatewaysCounter DiscoveredGatewaysCounter) (telemetry.Workflow, error) {
	_ = "STUB: not implemented"
	return *new(telemetry.Workflow), nil
}

// DiscoveredGatewaysCountProvider is a provider that reports the number of currently discovered Gateways.
type DiscoveredGatewaysCountProvider struct {
	counter DiscoveredGatewaysCounter
}

func NewDiscoveredGatewaysCountProvider(counter DiscoveredGatewaysCounter) (*DiscoveredGatewaysCountProvider, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

const (
	DiscoveredGatewaysCountProviderName = "discovered_gateways_count"
	DiscoveredGatewaysCountProviderKind = provider.Kind(DiscoveredGatewaysCountProviderName)
	DiscoveredGatewaysCountKey          = types.ProviderReportKey(DiscoveredGatewaysCountProviderName)
)

func (d *DiscoveredGatewaysCountProvider) Name() string { _ = "STUB: not implemented"; return "" }

func (d *DiscoveredGatewaysCountProvider) Kind() provider.Kind {
	_ = "STUB: not implemented"
	return *new(provider.Kind)
}

func (d *DiscoveredGatewaysCountProvider) Provide(context.Context) (types.ProviderReport, error) {
	_ = "STUB: not implemented"
	return *new(types.ProviderReport), nil
}
