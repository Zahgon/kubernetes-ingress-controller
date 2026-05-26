package configfetcher

import (
	"github.com/kong/go-database-reconciler/pkg/utils"
	"github.com/kong/go-kong/kong"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
)

// -----------------------------------------------------------------------------
// KongRawState to KongState conversion functions
// -----------------------------------------------------------------------------

// KongRawStateToKongState converts a Deck kongRawState to a KIC KongState.
func KongRawStateToKongState(rawstate *utils.KongRawState) *kongstate.KongState {
	_ = "STUB: not implemented"
	return nil
}

func rawPluginsToPlugins(plugins []*kong.Plugin) []kong.Plugin {
	_ = "STUB: not implemented"
	return nil
}

func rawTargetsToTargets(targets []*kong.Target) []kongstate.Target {
	_ = "STUB: not implemented"
	return nil
}

func rawCertificatesToCertificates(certificates []*kong.Certificate) []kongstate.Certificate {
	_ = "STUB: not implemented"
	return nil
}

func rawCACertificatesToCACertificates(caCertificates []*kong.CACertificate) []kong.CACertificate {
	_ = "STUB: not implemented"
	return nil
}

func rawVaultsToVaults(rawVaults []*kong.Vault) []kongstate.Vault {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// Sanitization functions
// -----------------------------------------------------------------------------

func sanitizeKongService(service kong.Service) kong.Service {
	_ = "STUB: not implemented"
	return *new(kong.Service)
}

func sanitizeKongRoute(route kong.Route) kong.Route {
	_ = "STUB: not implemented"
	return *new(kong.Route)
}

func sanitizeUpstream(upstream kongstate.Upstream) kongstate.Upstream {
	_ = "STUB: not implemented"
	return *new(kongstate.Upstream)
}

func sanitizePlugin(plugin kong.Plugin) kong.Plugin {
	_ = "STUB: not implemented"
	return *new(kong.Plugin)
}

func sanitizeCertificate(certificate kong.Certificate) kong.Certificate {
	_ = "STUB: not implemented"
	return *new(kong.Certificate)
}

func sanitizeCACertificate(caCertificate kong.CACertificate) kong.CACertificate {
	_ = "STUB: not implemented"
	return *new(kong.CACertificate)
}

func sanitizeVault(v kong.Vault) kong.Vault { _ = "STUB: not implemented"; return *new(kong.Vault) }

func sanitizeConsumer(consumer kong.Consumer) kong.Consumer {
	_ = "STUB: not implemented"
	return *new(kong.Consumer)
}

func sanitizeConsumerGroup(consumerGroup kong.ConsumerGroup) kong.ConsumerGroup {
	_ = "STUB: not implemented"
	return *new(kong.ConsumerGroup)
}

type authT interface {
	*kong.KeyAuth |
		*kong.HMACAuth |
		*kong.JWTAuth |
		*kong.BasicAuth |
		*kong.ACLGroup |
		*kong.Oauth2Credential |
		*kong.MTLSAuth
}

func sanitizeAuth[t authT](auth t) { _ = "STUB: not implemented"; return }
