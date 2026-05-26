package util

import (
	corev1 "k8s.io/api/core/v1"
)

// ExtractKongCredentialType returns the credential type of a Secret or an error if no credential type is present.
func ExtractKongCredentialType(secret *corev1.Secret) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
