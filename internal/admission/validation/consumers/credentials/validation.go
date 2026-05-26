// Package credentials includes validators for the credentials provided for KongConsumers.
package credentials

import (
	corev1 "k8s.io/api/core/v1"
)

// -----------------------------------------------------------------------------
//  Validation - Public Functions
// -----------------------------------------------------------------------------

// ValidateCredentials performs basic validation on a credential secret given
// the Kubernetes secret which contains credentials data.
func ValidateCredentials(secret *corev1.Secret) error { _ = "STUB: not implemented"; return nil }

// this shouldn't occur, since we check this earlier in the admission controller's handleSecret function, but
// checking here also in case a refactor removes that

// verify that the credential type provided is valid

// skip further validation if the credential type is not supported.

// Check if we're dealing with a JWT credential with an HMAC algorithm.
// In this case, the rsa_public_key field is not required.

// verify that all required fields are present

// Ignore missing rsa_public_key for jwt credentials with HMAC algorithm

// Ignore missing secret for jwt credentials with non HMAC algorithm

// verify whether the required field is missing

// verify whether the required field is present, but missing data

// report on any required fields that were missing

// report on any required fields that were present, but were missing actual data

// -----------------------------------------------------------------------------
//  Validation - Credentials
// -----------------------------------------------------------------------------

// Credential is a metadata struct to help validate the contents of
// consumer credentials, particularly unique constraints on the underlying data.
type Credential struct {
	// Type indicates the credential type, which will reference one of the types
	// in the SupportedTypes set.
	Type string

	// Key is the key for the credentials data
	Key string

	// Value is the data provided for the key
	Value string
}

// -----------------------------------------------------------------------------
// Validation - Validating Index
// -----------------------------------------------------------------------------

// Index is a map of credentials types to a map of credential keys to the underlying
// values already seen for that type and key. This type is used as a history tracker
// for validation so that callers can keep track of the credentials they've seen thus
// far and validate whether new credentials they encounter are in violation of any
// constraints on their respective types.
type Index map[string]map[string]map[string]struct{}

// ValidateCredentialsForUniqueKeyConstraints will attempt to add a new Credential to the CredentialsTypeMap
// and will validate it for both normal structure validation and for
// unique key constraint violations.
func (cs Index) ValidateCredentialsForUniqueKeyConstraints(secret *corev1.Secret) error {
	_ = "STUB: not implemented"
	return nil
}

// the additional key/values are optional, but must be validated
// for unique constraint violations. Using an index of credentials
// validation will be checked on any Add() to the index, so errors
// from this include the unique key constraint errors.

// -----------------------------------------------------------------------------
// Valdating Index - Private Methods
// -----------------------------------------------------------------------------

func (cs Index) add(newCred Credential) error {
	_ = "STUB: not implemented"
	// retrieve all the keys which are constrained for this type
	return nil
}

// there are no constraints for this credType

// for each key which is constrained for this type check the existing list
// to see if there are any violations of that constraint given the new credentials

// this key has constraints on it, we need to check for violations

// if needed, initialize the index

// if we make it here there's been no constraint violation, add it to the index

func algoIsHMAC(algo string) bool { _ = "STUB: not implemented"; return false }
