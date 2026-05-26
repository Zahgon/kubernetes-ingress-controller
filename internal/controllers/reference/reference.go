package reference

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
)

const (
	VersionV1      = "v1"
	KindSecret     = "Secret"
	KindConfigMap  = "ConfigMap"
	CACertLabelKey = "konghq.com/ca-cert"
)

type secretOrConfigMapT interface {
	client.Object

	*corev1.ConfigMap |
		*corev1.Secret
}

// UpdateReferencesToSecretOrConfigMap updates the reference records between referrer and each secret or configmap
// in namespacedNames in record cache.
func UpdateReferencesToSecretOrConfigMap[t secretOrConfigMapT](
	ctx context.Context,
	c client.Client,
	indexers CacheIndexers,
	dataplaneClient controllers.DataPlaneClient,
	referrer client.Object,
	referencedSecretOrConfigMapNameMap map[k8stypes.NamespacedName]struct{},
	referencedObject t,
) error {
	_ = "STUB: not implemented"
	return nil
}

// Here we update the reference relationship even when the referred secret or configmap does not exist yet
// If the referred secret or configmap is created, it could be reconciled in secret or configmap controller.

// removeOutdatedReferencesToSecretOrConfigMap removes outdated reference records to secrets or configmaps
// in reference indexer.
// objects that are referred by referrer are passed in referredSecretOrConfigMapNameMap parameter.
// If a secret or a configmap is not referenced by any other object after deleting outdated reference records,
// and it does not have label "konghq.com/ca-cert:true", it is not possible to be used in Kong gateway config
// and should be removed from the object cache inside KongClient.
func removeOutdatedReferencesToSecretOrConfigMap(
	ctx context.Context,
	indexers CacheIndexers,
	c client.Client,
	dataplaneClient controllers.DataPlaneClient,
	referrer client.Object,
	referredSecretOrConfigMapNameMap map[k8stypes.NamespacedName]struct{},
) error {
	_ = "STUB: not implemented"
	return nil
}

// if the secret or configmap is still referenced, no operations are taken so continue here.

// remove the secret or configmap in object cache if it is not referred and does not have label "konghq.com/ca-cert:true".
// Do this check and delete when the reference count may be reduced by 1.

// retrieve the secret or configmap in k8s and check it has the label.

// if the secret or configmap exists in k8s and has the label, we should not delete it in object cache.

// if the secret or configmap does not exist in k8s, we ignore the error and continue the check and delete operation.
// for other errors, we return the error and stop the operation.

// DeleteReferencesByReferrer deletes all reference records with specified referrer
// in reference cache.
// If the affected secret is not referred by any other objects, it deletes the secret in object cache.
func DeleteReferencesByReferrer(indexers CacheIndexers, dataplaneClient controllers.DataPlaneClient, referrer client.Object) error {
	_ = "STUB: not implemented"
	return nil
}

// delete(gc) the reference record between referrer and referent.

// delete the referent in object cache if it is a secret and it is not referenced anymore.
