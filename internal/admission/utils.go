package admission

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"

	credsvalidation "github.com/kong/kubernetes-ingress-controller/v3/internal/admission/validation/consumers/credentials"
)

// -----------------------------------------------------------------------------
// KongHTTPValidator - Private Functions
// -----------------------------------------------------------------------------

// listManagedConsumersReferencingCredentialsSecret takes a Secret and a list of KongConsumers.
// It returns a list of KongConsumers that reference that Secret as a credential.
func listManagedConsumersReferencingCredentialsSecret(secret corev1.Secret, managedConsumers []*configurationv1.KongConsumer) []*configurationv1.KongConsumer {
	_ = "STUB: not implemented"
	// determine if this credential is being actively referenced by a consumer
	return nil
}

// verify that the secret is actually in the same namespace (its possible for
// there to be name duplication across multiple namespaces).

// verify whether the consumer in this same namespace as the secret
// actually references it as a credential.

// this credential is referred to from a consumer

// globalValidationIndexForCredentials builds an index of all consumer credentials
// using a given controller-runtime client. This provides an index based on
// ALL namespaces in the cluster. This can be very expensive with high numbers
// of consumer credentials, particularly if the client you provide is not cached
//
// if the caller is building the index to validate updates for specific secrets
// and those secrets should be excluded from the index because they will be added
// later, a map of the namespace and name of those secrets can be provided to exclude them.
func globalValidationIndexForCredentials(ctx context.Context, managerClient client.Client, consumers []*configurationv1.KongConsumer, ignoredSecrets map[string]map[string]struct{}) (credsvalidation.Index, error) {
	_ = "STUB: not implemented"
	// pull the reference secrets for credentials from each consumer in the list
	return *new(credsvalidation.Index), nil
}

// if its been requested that this secret be specifically ignored
// (e.g. that secret is being updated and will soon have new values)
// then don't add it to the index.

// grab a copy of the credential secret

// ignore missing secrets

// add the credential secret to the index
