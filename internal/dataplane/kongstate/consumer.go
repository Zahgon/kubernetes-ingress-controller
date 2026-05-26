package kongstate

import (
	"github.com/kong/go-kong/kong"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/util"
)

// Consumer holds a Kong consumer and its plugins and credentials.
type Consumer struct {
	kong.Consumer
	Plugins        []kong.Plugin
	ConsumerGroups []kong.ConsumerGroup

	KeyAuths   []*KeyAuth
	HMACAuths  []*HMACAuth
	JWTAuths   []*JWTAuth
	BasicAuths []*BasicAuth
	ACLGroups  []*ACLGroup

	Oauth2Creds []*Oauth2Credential
	MTLSAuths   []*MTLSAuth

	K8sKongConsumer configurationv1.KongConsumer
}

// SanitizedCopy returns a shallow copy with sensitive values redacted best-effort.
func (c *Consumer) SanitizedCopy(uuidGenerator util.UUIDGenerator) Consumer {
	_ = "STUB: not implemented"
	return *new(Consumer)
}

func (c *Consumer) SetCredential(credType string, credConfig any, tags []*string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}
