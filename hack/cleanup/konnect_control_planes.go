package main

import (
	"context"
	"time"

	"github.com/go-logr/logr"

	sdkkonnectgo "github.com/Kong/sdk-konnect-go"
)

const (
	konnectControlPlanesLimit     = int64(100)
	timeUntilControlPlaneOrphaned = time.Hour
)

// cleanupKonnectControlPlanes deletes orphaned control planes created by the tests and their roles.
func cleanupKonnectControlPlanes(ctx context.Context, log logr.Logger) error {
	_ = "STUB: not implemented"
	// NOTE: The domain for global endpoints is overridden in cleanup.yaml workflow.
	// See https://github.com/Kong/sdk-konnect-go/issues/20 for details
	return nil
}

// We have to manually delete roles created for the control plane because Konnect doesn't do it automatically.
// If we don't do it, we will eventually hit a problem with Konnect APIs answering our requests with 504s
// because of a performance issue when there's too many roles for the account
// (see https://konghq.atlassian.net/browse/TPS-1319).
//
// We can drop this once the automated cleanup is implemented on Konnect side:
// https://konghq.atlassian.net/browse/TPS-1453.

// findOrphanedControlPlanes finds control planes that were created by the tests and are older than timeUntilControlPlaneOrphaned.
func findOrphanedControlPlanes(
	ctx context.Context,
	log logr.Logger,
	c *sdkkonnectgo.ControlPlanes,
) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// deleteControlPlanes deletes control planes by their IDs.
func deleteControlPlanes(
	ctx context.Context,
	log logr.Logger,
	sdk *sdkkonnectgo.ControlPlanes,
	cpsIDs []string,
) error {
	_ = "STUB: not implemented"
	return nil
}

// findOrphanedRolesToDelete gets a list of roles that belong to the orphaned control planes.
func findOrphanedRolesToDelete(
	ctx context.Context,
	log logr.Logger,
	sdk *sdkkonnectgo.Roles,
	orphanedCPsIDs []string,
	userID string,
) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NOTE: Sadly we can't do filtering here (yet?) because ListUserRolesQueryParamFilter
// can only match by exact name and we match against a list of orphaned control plane IDs.

// deleteRoles deletes roles by their IDs.
func deleteRoles(
	ctx context.Context,
	log logr.Logger,
	sdk *sdkkonnectgo.Roles,
	userID string,
	rolesIDsToDelete []string,
) error {
	_ = "STUB: not implemented"
	return nil
}
