package kongstate

import (
	corev1 "k8s.io/api/core/v1"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"
)

// CredentialConflictsDetector registers all credentials and detects conflicts globally using indices.
type CredentialConflictsDetector struct {
	keyAuthsByKey               credentialIndex
	hmacAuthsByUsername         credentialIndex
	jwtAuthsByByKey             credentialIndex
	basicAuthsByUsername        credentialIndex
	oauth2CredentialsByClientID credentialIndex
}

func NewCredentialConflictsDetector() *CredentialConflictsDetector {
	_ = "STUB: not implemented"
	return nil
}

func (d *CredentialConflictsDetector) RegisterForConflictDetection(
	cred any,
	credSource *corev1.Secret,
	consumerRef *configurationv1.KongConsumer,
) {
	_ = "STUB: not implemented"
	return
}

// ACLs do not have any unique field to index on.

// MTLSAuths do not have any unique field to index on.

// DetectConflicts returns all conflicts detected.
func (d *CredentialConflictsDetector) DetectConflicts() []CredentialConflict {
	_ = "STUB: not implemented"
	return nil
}

// If there are more than one credential with the same key, it's a conflict.

// CredentialConflict represents a conflict in credentials.
type CredentialConflict struct {
	// Message is the human-readable message for the conflict.
	Message string

	// Credential is the conflicting credential and its associated consumer.
	Credential CredentialWithConsumer
}

// CredentialWithConsumer represents a credential and its associated consumer.
type CredentialWithConsumer struct {
	CredentialSecret *corev1.Secret
	Consumer         *configurationv1.KongConsumer
}

// credentialIndex is an index for credentials.
type credentialIndex struct {
	// name is the field name to index on.
	name string

	// index is the actual index.
	index map[string][]CredentialWithConsumer
}

func newCredentialIndex(name string) credentialIndex {
	_ = "STUB: not implemented"
	return *new(credentialIndex)
}

// add adds a credential to the index.
func (c credentialIndex) add(key string, cred CredentialWithConsumer) {
	_ = "STUB: not implemented"
	return
}
