package configfetcher

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/kong/go-database-reconciler/pkg/dump"
	"github.com/kong/go-database-reconciler/pkg/utils"
	"github.com/kong/go-kong/kong"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/license"
)

type LastValidConfigFetcher interface {
	// TryFetchingValidConfigFromGateways tries to fetch a valid configuration from all gateways and persists it if found.
	TryFetchingValidConfigFromGateways(ctx context.Context, logger logr.Logger, gatewayClients []*adminapi.Client, customEntityTypes []string) error

	// LastValidConfig returns the last valid config and true if there's one available. Otherwise, second return value is false.
	LastValidConfig() (*kongstate.KongState, bool)

	// StoreLastValidConfig stores a given configuration as the last valid config. Should be used when the configuration was successfully accepted by a gateway.
	StoreLastValidConfig(s *kongstate.KongState)
}

type DefaultKongLastGoodConfigFetcher struct {
	config         dump.Config
	lastValidState *kongstate.KongState
	// fillIDs enables the last valid kongState to be filled in the IDs fields of Kong entities
	// - Services, Routes, and Consumers - based on their names. It ensures that IDs remain
	// stable across restarts of the controller.
	fillIDs bool
	// workspace is the workspace name used in generating deterministic IDs. Only used when fillIDs = true.
	workspace string
	// licenseGetter is an optional license provider.
	licenseGetter license.Getter
}

func NewDefaultKongLastGoodConfigFetcher(fillIDs bool, workspace string) *DefaultKongLastGoodConfigFetcher {
	_ = "STUB: not implemented"
	return nil
}

// InjectLicenseGetter adds a license getter to the config fetcher.
func (cf *DefaultKongLastGoodConfigFetcher) InjectLicenseGetter(licenseGetter license.Getter) {
	_ = "STUB: not implemented"
	return
}

func (cf *DefaultKongLastGoodConfigFetcher) LastValidConfig() (*kongstate.KongState, bool) {
	_ = "STUB: not implemented"
	return nil, false

	// TODO the translator version of this also has a condition on
	// `t.featureFlags.EnterpriseEdition == true`. This isn't a typical feature
	// flag, and is instead set based on whether we see we're talking to a
	// kong-gateway image. It's not used for anything other than the license.
	// Do we actually need this? While the OSS image does not recognize license
	// entities, you'll only have license entities if you created a KongLicense
	// or set up Konnect credentials that can pull one. In either of those
	// cases you arguably _should_ be using the kong-gateway image, so we
	// shouldn't really exclude it if you're not :thinking:
}

// TODO cf.lastValidState is a pointer, and a pointer to a rather large
// struct we probably don't want to copy. this assignment without
// copying it does actually _modify_ the last good config, and could
// technically transform it from valid to invalid in a contrived
// scenario where the config had a valid license and the environment
// provided an invalid one.
//
// The environment arguably shouldn't provide an invalid one, but we
// have seen Konnect provide invalid licenses (though we think this was
// a fluke due to a change in their license management code), and you
// could potentially overwrite your previously valid KongLicense with
// garbage.
//
// On the other hand, any license in the last valid config would simply
// be whatever license you had when the config was last valid. That
// license could have since expired, and attempting to use it would
// fail. Using the latest available license is the better option in
// that case.
//
// We can reasonably expect Konnect to provide valid licenses (Konnect
// needs to fix something if they aren't) and a broken KongLicense is
// something you should be able to fix easily: you should only have one
// of them managed by the superuser, so there shouldn't be any
// confusion around where it's coming from.

func (cf *DefaultKongLastGoodConfigFetcher) StoreLastValidConfig(s *kongstate.KongState) {
	_ = "STUB: not implemented"
	return
}

func (cf *DefaultKongLastGoodConfigFetcher) TryFetchingValidConfigFromGateways(
	ctx context.Context,
	logger logr.Logger,
	gatewayClients []*adminapi.Client,
	customEntityTypes []string,
) error {
	_ = "STUB: not implemented"
	return nil
}

// Copy the dump configuration and add custom entity types to fetch config with custom entities.

// Get the first good one as the one to be used.

// If we've found at least one good configuration, we can return early without an error.
// We got what we wanted, which is the last good configuration.

func (cf *DefaultKongLastGoodConfigFetcher) getKongRawState(ctx context.Context, client *kong.Client, config dump.Config) (*utils.KongRawState, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (cf *DefaultKongLastGoodConfigFetcher) getKongStatus(ctx context.Context, client *kong.Client) (*kong.Status, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
