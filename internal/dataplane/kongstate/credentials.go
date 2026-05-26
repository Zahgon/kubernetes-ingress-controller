package kongstate

import (
	"github.com/kong/go-kong/kong"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/util"
)

// redactedString is used to redact sensitive values in the KongState.
// It uses a vault URI to pass Konnect Admin API validations (e.g. when a TLS key is expected, it's only possible
// to pass a valid key or a vault URI).
var redactedString = kong.String("{vault://redacted-value}")

// randRedactedString is used to redact sensitive values in the KongState when the value must be random to avoid
// collisions.
func randRedactedString(uuidGenerator util.UUIDGenerator) *string {
	_ = "STUB: not implemented"
	return nil
}

// KeyAuth represents a key-auth credential.
type KeyAuth struct {
	kong.KeyAuth
}

// HMACAuth represents a HMAC credential.
type HMACAuth struct {
	kong.HMACAuth
}

// JWTAuth represents a JWT credential.
type JWTAuth struct {
	kong.JWTAuth
}

// BasicAuth represents a basic authentication credential.
type BasicAuth struct {
	kong.BasicAuth
}

// ACLGroup represents an ACL associated with a consumer. Due to ACL implementation in Kong being similar to
// credentials, ACLs are treated as credentials, too.
type ACLGroup struct {
	kong.ACLGroup
}

// Oauth2Credential represents an OAuth2 client configuration including credentials.
type Oauth2Credential struct {
	kong.Oauth2Credential
}

// MTLSAuth represents an MTLS auth credential.
type MTLSAuth struct {
	kong.MTLSAuth
}

func NewKeyAuth(config any) (*KeyAuth, error) { _ = "STUB: not implemented"; return nil, nil }

// TODO we perform these validity checks here because passing credentials without these fields will panic deck
// later on. Ideally this should not be handled in the controller, but we cannot currently handle it elsewhere
// (i.e. in deck or go-kong) without entering a sync failure loop that cannot actually report the problem
// piece of configuration. if we can address those limitations, we should remove these checks.
// See https://github.com/Kong/deck/pull/223 and https://github.com/Kong/kubernetes-ingress-controller/issues/532
// for more discussion.

func NewHMACAuth(config any) (*HMACAuth, error) { _ = "STUB: not implemented"; return nil, nil }

func NewJWTAuth(config any) (*JWTAuth, error) { _ = "STUB: not implemented"; return nil, nil }

// This is treated specially because only this
// field might be omitted by user under the expectation
// that Kong will insert the default.
// If we don't set it, decK will detect a diff and PUT this
// credential everytime it performs a sync operation, which
// leads to unnecessary cache invalidations in Kong.

func NewBasicAuth(config any) (*BasicAuth, error) { _ = "STUB: not implemented"; return nil, nil }

func NewACLGroup(config any) (*ACLGroup, error) { _ = "STUB: not implemented"; return nil, nil }

func NewOauth2Credential(config any) (*Oauth2Credential, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewMTLSAuth(config any) (*MTLSAuth, error) { _ = "STUB: not implemented"; return nil, nil }

// SanitizedCopy returns a shallow copy with sensitive values redacted best-effort.
func (c *KeyAuth) SanitizedCopy(uuidGenerator util.UUIDGenerator) *KeyAuth {
	_ = "STUB: not implemented"
	return nil
}

// Consumer field omitted

// SanitizedCopy returns a shallow copy with sensitive values redacted best-effort.
func (c *HMACAuth) SanitizedCopy() *HMACAuth { _ = "STUB: not implemented"; return nil }

// Consumer field omitted

// SanitizedCopy returns a shallow copy with sensitive values redacted best-effort.
func (c *JWTAuth) SanitizedCopy() *JWTAuth { _ = "STUB: not implemented"; return nil }

// Consumer field omitted

// despite field name, "key" is an identifier

// SanitizedCopy returns a shallow copy with sensitive values redacted best-effort.
func (c *BasicAuth) SanitizedCopy() *BasicAuth { _ = "STUB: not implemented"; return nil }

// Consumer field omitted

// SanitizedCopy returns a shallow copy with sensitive values redacted best-effort.
func (c *Oauth2Credential) SanitizedCopy() *Oauth2Credential { _ = "STUB: not implemented"; return nil }

// Consumer field omitted

func decodeCredential(credConfig any,
	credStructPointer any,
) error {
	_ = "STUB: not implemented"
	return nil
}
