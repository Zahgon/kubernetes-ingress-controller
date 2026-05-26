package sendconfig

import (
	"context"
	"sync"

	"github.com/blang/semver/v4"
	"github.com/go-logr/logr"
	"github.com/kong/go-database-reconciler/pkg/diff"
	"github.com/kong/go-database-reconciler/pkg/dump"
	"github.com/kong/go-database-reconciler/pkg/file"
	"github.com/kong/go-database-reconciler/pkg/state"
	"github.com/kong/go-kong/kong"
	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/diagnostics"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/metrics"
)

// UpdateStrategyDBMode implements the UpdateStrategy interface. It updates Kong's data-plane
// configuration using decK's syncer.
type UpdateStrategyDBMode struct {
	client            *kong.Client
	dumpConfig        dump.Config
	version           semver.Version
	concurrency       int
	diagnostic        *diagnostics.Client
	isKonnect         bool
	logger            logr.Logger
	resourceErrors    []ResourceError
	resourceErrorLock sync.Mutex
}

// UpdateStrategyDBModeOpt is a functional option for UpdateStrategyDBMode.
type UpdateStrategyDBModeOpt func(*UpdateStrategyDBMode)

// WithDiagnostic sets the diagnostic server to send diffs to.
func WithDiagnostic(diagnostic *diagnostics.Client) UpdateStrategyDBModeOpt {
	_ = "STUB: not implemented"
	return *new(UpdateStrategyDBModeOpt)
}

func NewUpdateStrategyDBMode(
	client *kong.Client,
	dumpConfig dump.Config,
	version semver.Version,
	concurrency int,
	logger logr.Logger,
	opts ...UpdateStrategyDBModeOpt,
) *UpdateStrategyDBMode {
	_ = "STUB: not implemented"
	return nil
}

func NewUpdateStrategyDBModeKonnect(
	client *kong.Client,
	dumpConfig dump.Config,
	version semver.Version,
	concurrency int,
	logger logr.Logger,
) *UpdateStrategyDBMode {
	_ = "STUB: not implemented"
	return nil
}

func (s *UpdateStrategyDBMode) Update(ctx context.Context, targetContent ContentWithHash) (mo.Option[int], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// as of GDR 1.8 we should always get a plain error set in addition to resourceErrors, so returning resourceErrors
// here should not be necessary. Return it anyway as a future-proof because why not.

// For DB-mode there is no size to return, so we return None in case of success too.

// HandleEvents handles logging and error reporting for individual entity change events generated during a sync by
// looping over an event channel. It terminates when its context dies.
func (s *UpdateStrategyDBMode) HandleEvents(
	ctx context.Context,
	events chan diff.EntityAction,
	diagnostic *diagnostics.Client,
	hash string,
) {
	_ = "STUB: not implemented"
	return
}

// TODO https://github.com/Kong/go-database-reconciler/issues/120
// GDR can sometimes send phantom events with no content whatsoever. This is a bug, but its cause is
// unclear. Ideally this is fixed in GDR and those events never get sent here, but as a workaround we can just
// discard anything that has no Action value as garbage, to avoid it showing up in the report endpoint.

// Release resource error lock before sending diffs to diagnostic server to prevent blocking of main procedure of updating.

func resourceErrorFromEntityAction(event diff.EntityAction) (ResourceError, error) {
	_ = "STUB: not implemented"

	// GDR may produce an old only (delete), new only (create), or both (update) in an event. tags should be identical
	// but we arbitrarily pull from new.
	return *new(ResourceError), nil
}

// GDR makes frequent use of "any" for its various entity handlers. It does not use interfaces that would allow us
// to guarantee that a particular entity does indeed have tags or similar and retrieve them. We're unlikely to
// refactor this any time soon, so in absence of proper interface methods, we pray that the entity probably has tags,
// which is a reasonable assumption as anything KIC can manage does. The reflect-fu here is sinister and menacing,
// but should spit out tags unless something has gone wrong.

// We need to fail fast here because FieldByName() will panic on non-Struct Kinds.

// This omits ID, which should be available but requires similar reflect gymnastics as Tags, and probably isn't worth
// it.

// /config flattened errors have a structured set of field to error reasons, whereas GDR errors are just plain
// un-parsed admin API endpoint strings. These will often mention a field within the string, e.g.
// schema violation (methods: cannot set 'methods' when 'protocols' is 'grpc' or 'grpcs')
// has "methods", but we'd need to do string parsing to extract it, and we may not catch all possible error types.
// This lazier approach just dumps the full error string as a single problem, which is probably good enough.

func (s *UpdateStrategyDBMode) MetricsProtocol() metrics.Protocol {
	_ = "STUB: not implemented"
	return *new(metrics.Protocol)
}

func (s *UpdateStrategyDBMode) Type() string { _ = "STUB: not implemented"; return "" }

func (s *UpdateStrategyDBMode) currentState(ctx context.Context) (*state.KongState, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *UpdateStrategyDBMode) targetState(
	ctx context.Context,
	currentState *state.KongState,
	targetContent *file.Content,
) (*state.KongState, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// refillPluginIDs keeps the plugin ID in the target state if there are already the same plugin
// (identified by plugin name and attached service, route, consumer, consumer group) in the current state.
// This prevents conflicts during the upgrade where the existing plugins have different IDs with the ID generated in building kong state.
func (s *UpdateStrategyDBMode) refillPluginIDs(currentState *state.KongState, targetState *state.KongState) error {
	_ = "STUB: not implemented"
	return nil
}

// For each existing plugin in the DB, we look for the same plugin in the target state and re-fill the ID.

// If the same plugin is in the target state and we have filled a different ID with the existing plugin,
// we re-fill the ID of the plugin in the target state to keep the ID the same as the existing plugin.

// The memdb to store the target state uses `id` to identify the plugin.
// So we need to delete the plugin with the new ID first then insert the same plugin with the same ID as the existing plugin.

// Ignore the error if the error is ErrNotFound indicating that the plugin with the ID does not exist.
// Otherwise, return the error and fail the update process.

// return error and fail the update process if we failed to add the plugin with the old ID back.
