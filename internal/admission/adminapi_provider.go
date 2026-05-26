package admission

import (
	"github.com/kong/go-kong/kong"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
)

// GatewayClientsProvider returns the most recent set of Gateway Admin API clients.
type GatewayClientsProvider interface {
	GatewayClients() []*adminapi.Client
}

// DefaultAdminAPIServicesProvider allows getting Admin API services that require having at least one Gateway discovered.
// In the case there's no Gateways, it will return `false` from every method, signalling there's no Gateway available.
type DefaultAdminAPIServicesProvider struct {
	gatewayClientsProvider GatewayClientsProvider
}

func NewDefaultAdminAPIServicesProvider(gatewaysProvider GatewayClientsProvider) *DefaultAdminAPIServicesProvider {
	_ = "STUB: not implemented"
	return nil
}

func (p DefaultAdminAPIServicesProvider) GetConsumersService() (kong.AbstractConsumerService, bool) {
	_ = "STUB: not implemented"
	return *new(kong.AbstractConsumerService), false
}

func (p DefaultAdminAPIServicesProvider) GetPluginsService() (kong.AbstractPluginService, bool) {
	_ = "STUB: not implemented"
	return *new(kong.AbstractPluginService), false
}

func (p DefaultAdminAPIServicesProvider) GetConsumerGroupsService() (kong.AbstractConsumerGroupService, bool) {
	_ = "STUB: not implemented"
	return *new(kong.AbstractConsumerGroupService), false
}

func (p DefaultAdminAPIServicesProvider) GetInfoService() (kong.AbstractInfoService, bool) {
	_ = "STUB: not implemented"
	return *new(kong.AbstractInfoService), false
}

func (p DefaultAdminAPIServicesProvider) GetRoutesService() (kong.AbstractRouteService, bool) {
	_ = "STUB: not implemented"
	return *new(kong.AbstractRouteService), false
}

func (p DefaultAdminAPIServicesProvider) GetVaultsService() (kong.AbstractVaultService, bool) {
	_ = "STUB: not implemented"
	return *new(kong.AbstractVaultService), false
}

func (p DefaultAdminAPIServicesProvider) GetSchemasService() (kong.AbstractSchemaService, bool) {
	_ = "STUB: not implemented"
	return *new(kong.AbstractSchemaService), false
}

func (p DefaultAdminAPIServicesProvider) designatedAdminAPIClient() (*kong.Client, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// For now using first client is kind of OK. Using Consumer and Plugin
// services from first kong client should theoretically return the same
// results as for all other clients. There might be instances where
// configurations in different Kong Gateways are ever so slightly
// different but that shouldn't cause a fatal failure.
//
// TODO: We should take a look at this sooner rather than later.
// https://github.com/Kong/kubernetes-ingress-controller/issues/3363
