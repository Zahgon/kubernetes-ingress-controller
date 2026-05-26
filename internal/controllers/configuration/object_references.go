package configuration

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	netv1 "k8s.io/api/networking/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"
	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
	ctrlref "github.com/kong/kubernetes-ingress-controller/v3/internal/controllers/reference"
)

// updateReferredObjects updates reference records where the referrer is the object in parameter obj.
// currently it only updates reference records to secrets, since we wanted to limit cache size of secrets:
// https://github.com/Kong/kubernetes-ingress-controller/issues/2868
func updateReferredObjects(
	ctx context.Context, client client.Client, refIndexers ctrlref.CacheIndexers, dataplaneClient controllers.DataPlane, obj client.Object,
) error {
	_ = "STUB: not implemented"
	return nil
}

// functions update***ReferredSecrets first list the secrets referred by object,
// then call UpdateReferencesToSecret to store reference records between the object and referred secrets,
// and also to remove the outdated reference records in cache where the secret is not referred by the obj specification anymore.

func listCoreV1ServiceReferredSecrets(service *corev1.Service) []k8stypes.NamespacedName {
	_ = "STUB: not implemented"
	return nil
}

func listNetV1IngressReferredSecrets(ingress *netv1.Ingress) []k8stypes.NamespacedName {
	_ = "STUB: not implemented"
	return nil
}

func listKongPluginReferredSecrets(plugin *configurationv1.KongPlugin) []k8stypes.NamespacedName {
	_ = "STUB: not implemented"
	return nil
}

func listKongClusterPluginReferredSecrets(plugin *configurationv1.KongClusterPlugin) []k8stypes.NamespacedName {
	_ = "STUB: not implemented"
	return nil
}

func listKongConsumerReferredSecrets(consumer *configurationv1.KongConsumer) []k8stypes.NamespacedName {
	_ = "STUB: not implemented"
	return nil
}

func listTCPIngressReferredSecrets(tcpIngress *configurationv1beta1.TCPIngress) []k8stypes.NamespacedName {
	_ = "STUB: not implemented"
	return nil
}
