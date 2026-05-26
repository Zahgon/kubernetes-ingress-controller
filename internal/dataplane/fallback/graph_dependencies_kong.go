package fallback

import (
	"sigs.k8s.io/controller-runtime/pkg/client"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"
	configurationv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1alpha1"
	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"
	incubatorv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/incubator/v1alpha1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// resolveKongPluginDependencies resolves potential dependencies for a KongPlugin object:
// - Secret.
func resolveKongPluginDependencies(cache store.CacheStores, kongPlugin *configurationv1.KongPlugin) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveKongClusterPluginDependencies resolves potential dependencies for a KongClusterPlugin object:
// - Secret.
func resolveKongClusterPluginDependencies(cache store.CacheStores, kongClusterPlugin *configurationv1.KongClusterPlugin) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveKongConsumerDependencies resolves potential dependencies for a KongConsumer object:
// - KongPlugin
// - KongClusterPlugin
// - Secret.
func resolveKongConsumerDependencies(cache store.CacheStores, kongConsumer *configurationv1.KongConsumer) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveKongConsumerSecretDependencies resolves Secret dependencies for a KongConsumer object.
func resolveKongConsumerSecretDependencies(cache store.CacheStores, kongConsumer *configurationv1.KongConsumer) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveKongConsumerGroupDependencies resolves potential dependencies for a KongConsumerGroup object:
// - KongPlugin
// - KongClusterPlugin.
func resolveKongConsumerGroupDependencies(cache store.CacheStores, kongConsumerGroup *configurationv1beta1.KongConsumerGroup) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveUDPIngressDependencies resolves potential dependencies for a UDPIngress object:
// - KongPlugin
// - KongClusterPlugin
// - Service.
func resolveUDPIngressDependencies(cache store.CacheStores, udpIngress *configurationv1beta1.UDPIngress) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveTCPIngressDependencies resolves potential dependencies for a TCPIngress object:
// - KongPlugin
// - KongClusterPlugin
// - Service.
func resolveTCPIngressDependencies(cache store.CacheStores, tcpIngress *configurationv1beta1.TCPIngress) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveKongServiceFacadeDependencies resolves potential dependencies for a KongServiceFacade object:
// - KongPlugin
// - KongClusterPlugin
// - KongUpstreamPolicy.
func resolveKongServiceFacadeDependencies(cache store.CacheStores, kongServiceFacade *incubatorv1alpha1.KongServiceFacade) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// resolveKongCustomEntityDependencies resolves potential dependencies for a KongCustomEntities object:
// - KongPlugin
// - KongClusterPlugin.
func resolveKongCustomEntityDependencies(cache store.CacheStores, obj *configurationv1alpha1.KongCustomEntity) []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// TODO: Cross-namespace references are not supported yet.
