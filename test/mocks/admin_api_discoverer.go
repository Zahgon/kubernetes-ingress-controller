package mocks

import (
	"context"
	"sync/atomic"

	discoveryv1 "k8s.io/api/discovery/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
)

// AdminAPIDiscoverer is a mock implementation of adminapi.Discoverer.
type AdminAPIDiscoverer struct {
	apisToReturn sets.Set[adminapi.DiscoveredAdminAPI]
	errToReturn  error

	getAdminAPIsForServiceCalledTimes     atomic.Int32
	adminAPIsFromEndpointSliceCalledTimes atomic.Int32
}

func NewAdminAPIDiscoverer(apisToReturn sets.Set[adminapi.DiscoveredAdminAPI], errToReturn error) *AdminAPIDiscoverer {
	_ = "STUB: not implemented"
	return nil
}

func (m *AdminAPIDiscoverer) GetAdminAPIsForService(context.Context, client.Client, k8stypes.NamespacedName) (
	sets.Set[adminapi.DiscoveredAdminAPI],
	error,
) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *AdminAPIDiscoverer) AdminAPIsFromEndpointSlice(discoveryv1.EndpointSlice) (
	sets.Set[adminapi.DiscoveredAdminAPI],
	error,
) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *AdminAPIDiscoverer) GetAdminAPIsForServiceCalledTimes() int {
	_ = "STUB: not implemented"
	return 0
}

func (m *AdminAPIDiscoverer) AdminAPIsFromEndpointSliceCalledTimes() int {
	_ = "STUB: not implemented"
	return 0
}
