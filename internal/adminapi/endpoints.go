package adminapi

import (
	"context"

	discoveryv1 "k8s.io/api/discovery/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// DiscoveredAdminAPI represents an Admin API discovered from a Kubernetes Service.
// For field Address use format https://<podIP>:<port>, and for field TLSServerName
// use format pod.<serviceName>.<namespace>.svc.
type DiscoveredAdminAPI struct {
	// Address format is https://10.68.0.5:8444.
	Address string
	// TLSServerName format is pod.dataplane-admin-kong-rqwr9-sc49t.default.svc.
	TLSServerName string
	// PodRef is the reference to the Pod with the above IP address.
	PodRef k8stypes.NamespacedName
}

type Discoverer struct {
	// portNames is the set of port names that Admin API Service ports will be
	// matched against.
	portNames sets.Set[string]
}

func NewDiscoverer(
	adminAPIPortNames sets.Set[string],
) (*Discoverer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetAdminAPIsForService performs an endpoint lookup, using provided kubeClient
// to list provided Admin API Service EndpointSlices.
// The retrieved EndpointSlices' ports are compared with the provided portNames set.
func (d *Discoverer) GetAdminAPIsForService(
	ctx context.Context,
	kubeClient client.Client,
	service k8stypes.NamespacedName,
) (sets.Set[DiscoveredAdminAPI], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Get all the EndpointSlices assigned to the provided service.

// AdminAPIsFromEndpointSlice returns a list of Admin APIs when given
// an EndpointSlice.
func (d *Discoverer) AdminAPIsFromEndpointSlice(
	endpoints discoveryv1.EndpointSlice,
) (sets.Set[DiscoveredAdminAPI], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// We do not take into account endpoints that are not backed by a Pod.

func adminAPIFromEndpoint(
	endpoint discoveryv1.Endpoint,
	port discoveryv1.EndpointPort,
	service k8stypes.NamespacedName,
	addressFamily discoveryv1.AddressType,
) (DiscoveredAdminAPI, error) {
	_ = "STUB: not implemented"
	return *new(DiscoveredAdminAPI), nil
}

// NOTE: Endpoint's addresses are assumed to be fungible, therefore we pick
// only the first one.
// For the context please see the `Endpoint.Addresses` godoc.

// NOTE: We assume https below because the referenced Admin API
// server will live in another Pod/elsewhere so allowing http would
// not be considered best practice.

// Address format:
//   - ipv4 - https://10.244.0.16:8444
//   - ipv6 - https://[fd00:10:244::d]:8444

// TLSServerName format doesn't need to include the IP address part, it's the same for
// ipv4 and ipv6: pod.dataplane-admin-kong-rqwr9-sc49t.default.svc.
// Currently for KGO certificates are generated like that:
// *.<service-name>.<namespace>.svc e.g.: *.dataplane-admin-kong-rqwr9-sc49t.default.svc, see
// https://github.com/Kong/gateway-operator/blob/8f009b49b622197ac083abae1c3606bc2c35114f/controller/dataplane/owned_resources.go#L30-L53
// In case of Ingress Chart TLS never worked out of the box (by default it's disabled), due to hardcoded service name in the
// https://github.com/Kong/charts/blob/1903dd5370e2d028ec31f6b3cec1414a55462ebd/charts/kong/templates/service-kong-admin.yaml#L35-L37
// Let's follow the same 4-parts pattern here, to satisfy wildcard. The first part
// can be arbitral so let's use "pod". Ditching the first part (wildcard certificate) is
// problematic, because this requires changes in the certificate generation logic and may
// break existing users' setups, but it can be done one day.
