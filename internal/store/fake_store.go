package store

import (
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	netv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/runtime"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"
	configurationv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1alpha1"
	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"
	incubatorv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/incubator/v1alpha1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// FakeObjects can be used to populate a fake Store.
type FakeObjects struct {
	IngressesV1                    []*netv1.Ingress
	IngressClassesV1               []*netv1.IngressClass
	HTTPRoutes                     []*gatewayapi.HTTPRoute
	UDPRoutes                      []*gatewayapi.UDPRoute
	TCPRoutes                      []*gatewayapi.TCPRoute
	TLSRoutes                      []*gatewayapi.TLSRoute
	GRPCRoutes                     []*gatewayapi.GRPCRoute
	ReferenceGrants                []*gatewayapi.ReferenceGrant
	Gateways                       []*gatewayapi.Gateway
	GatewayClasses                 []*gatewayapi.GatewayClass
	BackendTLSPolicies             []*gatewayapi.BackendTLSPolicy
	TCPIngresses                   []*configurationv1beta1.TCPIngress
	UDPIngresses                   []*configurationv1beta1.UDPIngress
	IngressClassParametersV1alpha1 []*configurationv1alpha1.IngressClassParameters
	Services                       []*corev1.Service
	EndpointSlices                 []*discoveryv1.EndpointSlice
	Secrets                        []*corev1.Secret
	ConfigMaps                     []*corev1.ConfigMap
	KongPlugins                    []*configurationv1.KongPlugin
	KongClusterPlugins             []*configurationv1.KongClusterPlugin
	KongIngresses                  []*configurationv1.KongIngress
	KongConsumers                  []*configurationv1.KongConsumer
	KongConsumerGroups             []*configurationv1beta1.KongConsumerGroup
	KongUpstreamPolicies           []*configurationv1beta1.KongUpstreamPolicy
	KongServiceFacades             []*incubatorv1alpha1.KongServiceFacade
	KongVaults                     []*configurationv1alpha1.KongVault
	KongCustomEntities             []*configurationv1alpha1.KongCustomEntity
}

// NewFakeStore creates a store backed by the objects passed in as arguments.
func NewFakeStore(
	objects FakeObjects,
) (Storer, error) {
	_ = "STUB: not implemented"
	return *new(Storer), nil
}

// NewFakeStoreEmpty creates a store with no objects.
func NewFakeStoreEmpty() Storer { _ = "STUB: not implemented"; return *new(Storer) }

// MarshalToYAML marshals the contents of every object in the store as YAML, separated by "---".
// This is useful for debugging.
func (objects FakeObjects) MarshalToYAML() ([]byte, error) {
	_ = "STUB: not implemented"
	// In many cases objects we'd like to dump do not have their GVK set, so we need to set it manually based on
	// their known type - otherwise the YAML dump will not work.
	return nil, nil
}

// fillGVKAndAppendToBuffer is a helper function that sets the GVK of the given object and appends it to the output.

// Let's gather all objects in a single generic slice.

// marshalObjToYAML marshals the given object as YAML.
// It uses the JSON printer to dump the object as JSON, and then converts the JSON to YAML because some of the objects
// we want to dump do not have YAML tags.
func marshalObjToYAML(obj runtime.Object) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
