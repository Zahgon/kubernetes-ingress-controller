/*
Copyright 2017 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package store

import (
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	netv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"
	configurationv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1alpha1"
	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"
	incubatorv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/incubator/v1alpha1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/annotations"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

const (
	caCertKey = "konghq.com/ca-cert"
	// IngressClassKongController is the string used for the Controller field of a recognized IngressClass.
	IngressClassKongController = "ingress-controllers.konghq.com/kong"
)

// Storer is the interface that wraps the required methods to gather information
// about ingresses, services, secrets and ingress annotations.
type Storer interface {
	UpdateCache(cs CacheStores)

	// Core Kubernetes resources.
	GetSecret(namespace, name string) (*corev1.Secret, error)
	GetConfigMap(namespace, name string) (*corev1.ConfigMap, error)
	GetService(namespace, name string) (*corev1.Service, error)
	GetEndpointSlicesForService(namespace, name string) ([]*discoveryv1.EndpointSlice, error)
	ListCACerts() ([]*corev1.Secret, []*corev1.ConfigMap, error)

	// Kong resources.
	GetKongIngress(namespace, name string) (*configurationv1.KongIngress, error)
	GetKongPlugin(namespace, name string) (*configurationv1.KongPlugin, error)
	GetKongClusterPlugin(name string) (*configurationv1.KongClusterPlugin, error)
	GetKongConsumer(namespace, name string) (*configurationv1.KongConsumer, error)
	GetKongConsumerGroup(namespace, name string) (*configurationv1beta1.KongConsumerGroup, error)
	GetIngressClassParametersV1Alpha1(ingressClass *netv1.IngressClass) (*configurationv1alpha1.IngressClassParameters, error)
	GetKongUpstreamPolicy(namespace, name string) (*configurationv1beta1.KongUpstreamPolicy, error)
	GetKongServiceFacade(namespace, name string) (*incubatorv1alpha1.KongServiceFacade, error)
	GetKongVault(name string) (*configurationv1alpha1.KongVault, error)
	GetKongCustomEntity(namespace, name string) (*configurationv1alpha1.KongCustomEntity, error)
	ListIngressClassParametersV1Alpha1() []*configurationv1alpha1.IngressClassParameters
	ListTCPIngresses() ([]*configurationv1beta1.TCPIngress, error)
	ListUDPIngresses() ([]*configurationv1beta1.UDPIngress, error)
	ListGlobalKongClusterPlugins() ([]*configurationv1.KongClusterPlugin, error)
	ListKongPlugins() []*configurationv1.KongPlugin
	ListKongClusterPlugins() []*configurationv1.KongClusterPlugin
	ListKongConsumers() []*configurationv1.KongConsumer
	ListKongConsumerGroups() []*configurationv1beta1.KongConsumerGroup
	ListKongVaults() []*configurationv1alpha1.KongVault
	ListKongCustomEntities() []*configurationv1alpha1.KongCustomEntity

	// Ingress API resources.
	GetIngressClassName() string
	GetIngressClassV1(name string) (*netv1.IngressClass, error)
	ListIngressesV1() []*netv1.Ingress
	ListIngressClassesV1() []*netv1.IngressClass

	// Gateway API resources.
	GetGateway(namespace string, name string) (*gatewayapi.Gateway, error)
	GetGatewayClass(name string) (*gatewayapi.GatewayClass, error)
	ListHTTPRoutes() ([]*gatewayapi.HTTPRoute, error)
	ListUDPRoutes() ([]*gatewayapi.UDPRoute, error)
	ListTCPRoutes() ([]*gatewayapi.TCPRoute, error)
	ListTLSRoutes() ([]*gatewayapi.TLSRoute, error)
	ListGRPCRoutes() ([]*gatewayapi.GRPCRoute, error)
	ListReferenceGrants() ([]*gatewayapi.ReferenceGrant, error)
	ListGateways() ([]*gatewayapi.Gateway, error)
	ListBackendTLSPoliciesByTargetService(service k8stypes.NamespacedName) ([]*gatewayapi.BackendTLSPolicy, error)
}

// Store implements Storer and can be used to list Ingress, Services
// and other resources from k8s APIserver. The backing stores should
// be synced and updated by the caller.
// It is ingressClass filter aware.
type Store struct {
	stores CacheStores

	ingressClass         string
	ingressClassMatching annotations.ClassMatching

	isValidIngressClass   func(objectMeta *metav1.ObjectMeta, annotation string, handling annotations.ClassMatching) bool
	isValidIngressV1Class func(ingress *netv1.Ingress, handling annotations.ClassMatching) bool

	logger logr.Logger
}

var _ Storer = &Store{}

// New creates a new object store to be used in the ingress controller.
func New(cs CacheStores, ingressClass string, logger logr.Logger) *Store {
	_ = "STUB: not implemented"
	return nil
}

// UpdateCache updates the cache stores in the Store.
func (s *Store) UpdateCache(cs CacheStores) {
	_ = "STUB: not implemented"

	// GetSecret returns a Secret using the namespace and name as key.
	return
}

func (s Store) GetSecret(namespace, name string) (*corev1.Secret, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetConfigMap returns a ConfigMap using the namespace and name as key.
func (s Store) GetConfigMap(namespace, name string) (*corev1.ConfigMap, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetService returns a Service using the namespace and name as key.
func (s Store) GetService(namespace, name string) (*corev1.Service, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListIngressesV1 returns the list of Ingresses in the Ingress v1 store.
func (s Store) ListIngressesV1() []*netv1.Ingress {
	_ = "STUB: not implemented"
	// filter ingress rules
	return nil
}

// ListIngressClassesV1 returns the list of Ingresses in the Ingress v1 store.
func (s Store) ListIngressClassesV1() []*netv1.IngressClass {
	_ = "STUB: not implemented"
	// filter ingress rules
	return nil
}

// ListIngressClassParametersV1Alpha1 returns the list of IngressClassParameters in the Ingress v1alpha1 store.
func (s Store) ListIngressClassParametersV1Alpha1() []*configurationv1alpha1.IngressClassParameters {
	_ = "STUB: not implemented"
	return nil
}

//nolint:prealloc

// List lists all objects of given type from the provided cache stores.
func List[T client.Object](cs CacheStores) ([]T, error) { _ = "STUB: not implemented"; return nil, nil }

// GetTypedStore returns a cache.Store for the given type.
func GetTypedStore[T client.Object](cs CacheStores) (cache.Store, error) {
	_ = "STUB: not implemented"
	return *new(cache.Store), nil
}

// ListHTTPRoutes returns the list of HTTPRoutes in the HTTPRoute cache store.
func (s Store) ListHTTPRoutes() ([]*gatewayapi.HTTPRoute, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListUDPRoutes returns the list of UDPRoutes in the UDPRoute cache store.
func (s Store) ListUDPRoutes() ([]*gatewayapi.UDPRoute, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListTCPRoutes returns the list of TCPRoutes in the TCPRoute cache store.
func (s Store) ListTCPRoutes() ([]*gatewayapi.TCPRoute, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListTLSRoutes returns the list of TLSRoutes in the TLSRoute cache store.
func (s Store) ListTLSRoutes() ([]*gatewayapi.TLSRoute, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListGRPCRoutes returns the list of GRPCRoutes in the GRPCRoute cache store.
func (s Store) ListGRPCRoutes() ([]*gatewayapi.GRPCRoute, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListReferenceGrants returns the list of ReferenceGrants in the ReferenceGrant cache store.
func (s Store) ListReferenceGrants() ([]*gatewayapi.ReferenceGrant, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListGateways returns the list of Gateways in the Gateway cache store.
func (s Store) ListGateways() ([]*gatewayapi.Gateway, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListBackendTLSPoliciesByTargetService returns the list of BackendTLSPolicies in the BackendTLSPolicy cache store.
// The policies are filtered by the target service.
func (s Store) ListBackendTLSPoliciesByTargetService(service k8stypes.NamespacedName) ([]*gatewayapi.BackendTLSPolicy, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListTCPIngresses returns the list of TCP Ingresses from
// configuration.konghq.com group.
func (s Store) ListTCPIngresses() ([]*configurationv1beta1.TCPIngress, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListUDPIngresses returns the list of UDP Ingresses.
func (s Store) ListUDPIngresses() ([]*configurationv1beta1.UDPIngress, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// older versions of the KIC do not support UDPIngress so short circuit to maintain support with them

// GetEndpointSlicesForService returns all EndpointSlices for service
// 'namespace/name' inside K8s.
func (s Store) GetEndpointSlicesForService(namespace, name string) ([]*discoveryv1.EndpointSlice, error) {
	_ = "STUB: not implemented"
	// EndpointSlices are tied to a Service via a label.
	return nil, nil
}

// Ensure the EndpointSlice is for the Service from the requested namespace.

// GetKongPlugin returns the 'name' KongPlugin resource in namespace.
func (s Store) GetKongPlugin(namespace, name string) (*configurationv1.KongPlugin, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetKongClusterPlugin returns the 'name' KongClusterPlugin resource.
func (s Store) GetKongClusterPlugin(name string) (*configurationv1.KongClusterPlugin, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetKongIngress returns the 'name' KongIngress resource in namespace.
func (s Store) GetKongIngress(namespace, name string) (*configurationv1.KongIngress, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetKongConsumer returns the 'name' KongConsumer resource in namespace.
func (s Store) GetKongConsumer(namespace, name string) (*configurationv1.KongConsumer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetKongConsumerGroup returns the 'name' KongConsumerGroup resource in namespace.
func (s Store) GetKongConsumerGroup(namespace, name string) (*configurationv1beta1.KongConsumerGroup, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s Store) GetIngressClassName() string { _ = "STUB: not implemented"; return "" }

// GetIngressClassV1 returns the 'name' IngressClass resource.
func (s Store) GetIngressClassV1(name string) (*netv1.IngressClass, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s Store) GetKongUpstreamPolicy(namespace, name string) (*configurationv1beta1.KongUpstreamPolicy, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s Store) GetKongServiceFacade(namespace, name string) (*incubatorv1alpha1.KongServiceFacade, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetIngressClassParametersV1Alpha1 returns IngressClassParameters for provided
// IngressClass.
func (s Store) GetIngressClassParametersV1Alpha1(ingressClass *netv1.IngressClass) (*configurationv1alpha1.IngressClassParameters, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetGateway returns gateway resource having specified namespace and name.
func (s Store) GetGateway(namespace string, name string) (*gatewayapi.Gateway, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetGatewayClass returns gatewayclass resource having the specified name.
func (s Store) GetGatewayClass(name string) (*gatewayapi.GatewayClass, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetKongVault returns kongvault resource having specified name.
func (s Store) GetKongVault(name string) (*configurationv1alpha1.KongVault, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s Store) GetKongCustomEntity(namespace, name string) (*configurationv1alpha1.KongCustomEntity, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListKongConsumers returns all KongConsumers filtered by the ingress.class
// annotation.
func (s Store) ListKongConsumers() []*configurationv1.KongConsumer {
	_ = "STUB: not implemented"
	return nil
}

// ListKongConsumerGroups returns all KongConsumerGroups filtered by the ingress.class
// annotation.
func (s Store) ListKongConsumerGroups() []*configurationv1beta1.KongConsumerGroup {
	_ = "STUB: not implemented"
	return nil
}

// ListGlobalKongClusterPlugins returns all KongClusterPlugin resources
// filtered by the ingress.class annotation and with the
// label global:"true".
func (s Store) ListGlobalKongClusterPlugins() ([]*configurationv1.KongClusterPlugin, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListKongClusterPlugins lists all KongClusterPlugins that match expected ingress.class annotation.
func (s Store) ListKongClusterPlugins() []*configurationv1.KongClusterPlugin {
	_ = "STUB: not implemented"
	return nil
}

// ListKongPlugins lists all KongPlugins.
func (s Store) ListKongPlugins() []*configurationv1.KongPlugin {
	_ = "STUB: not implemented"
	return nil
}

// ListCACerts returns all Secrets and ConfigMaps containing the label
// "konghq.com/ca-cert"="true".
func (s Store) ListCACerts() ([]*corev1.Secret, []*corev1.ConfigMap, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (s Store) ListKongVaults() []*configurationv1alpha1.KongVault {
	_ = "STUB: not implemented"
	return nil
}

func (s Store) ListKongCustomEntities() []*configurationv1alpha1.KongCustomEntity {
	_ = "STUB: not implemented"
	return nil
}

// getIngressClassHandling returns annotations.ExactOrEmptyClassMatch if an IngressClass is the default class, or
// annotations.ExactClassMatch if the IngressClass is not default or does not exist.
func (s Store) getIngressClassHandling() annotations.ClassMatching {
	_ = "STUB: not implemented"
	return *new(annotations.ClassMatching)
}

// convUnstructuredObj is a convenience function to quickly convert any runtime.Object where the underlying type
// is an *unstructured.Unstructured (client-go's dynamic client type) and convert that object to a runtime.Object
// which is backed by the API type it represents. You can use the GVK of the runtime.Object to determine what type
// you want to convert to. This function is meant so that storer implementations can optionally work with YAML files
// for caller convenience when initializing new CacheStores objects.
//
// TODO: upon some searching I didn't find an analog to this over in client-go (https://github.com/kubernetes/client-go)
// however I could have just missed it. We should switch if we find something better, OR we should contribute
// this functionality upstream.
func convUnstructuredObj(from, to runtime.Object) error { _ = "STUB: not implemented"; return nil }

// mkObjFromGVK is a factory function that returns a concrete implementation runtime.Object
// for the given GVK. Callers can then use `convert()` to convert an unstructured
// runtime.Object into a concrete one.
func mkObjFromGVK(gvk schema.GroupVersionKind) (runtime.Object, error) {
	_ = "STUB: not implemented"

	// ----------------------------------------------------------------------------
	// Kubernetes Core APIs
	// ----------------------------------------------------------------------------
	return *new(runtime.Object), nil
}

// ----------------------------------------------------------------------------
// Kubernetes Discovery APIs
// ----------------------------------------------------------------------------

// ----------------------------------------------------------------------------
// Kubernetes Gateway APIs
// ----------------------------------------------------------------------------

// ----------------------------------------------------------------------------
// Kong APIs
// ----------------------------------------------------------------------------
