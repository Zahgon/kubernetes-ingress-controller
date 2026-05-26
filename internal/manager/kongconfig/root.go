package kongconfig

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
	dpconf "github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/config"
)

// KongStartUpOptions includes start up configurations of Kong that could change behavior of Kong Ingress Controller.
// The fields are extracted from results of Kong gateway configuration root.
type KongStartUpOptions struct {
	DBMode       dpconf.DBMode
	RouterFlavor dpconf.RouterFlavor
	Version      kong.Version
}

// ValidateRoots checks if all provided kong roots are the same given that we
// only care about the fact that the following fields are the same:
// - database setting
// - router flavor
// - kong version.
func ValidateRoots(roots []Root, skipCACerts bool) (*KongStartUpOptions, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// To be dropped as a part of https://github.com/Kong/kubernetes-ingress-controller/issues/3590.

func extractConfigurationFromRoot(r Root) (map[string]any, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func DBModeFromRoot(r Root) (dpconf.DBMode, error) {
	_ = "STUB: not implemented"
	return *new(dpconf.DBMode), nil
}

func RouterFlavorFromRoot(r Root) (dpconf.RouterFlavor, error) {
	_ = "STUB: not implemented"
	return *new(dpconf.RouterFlavor), nil
}

func KongVersionFromRoot(r Root) (kong.Version, error) {
	_ = "STUB: not implemented"
	return *new(kong.Version), nil
}

// Root represents Kong Gateway configuration root.
type Root map[string]any

func (kr Root) Validate(skipCACerts bool) error { _ = "STUB: not implemented"; return nil }

func (kr Root) Key(skipCACerts bool) string { _ = "STUB: not implemented"; return "" }

func validateRootFunc(skipCACerts bool) func(Root, int) error {
	_ = "STUB: not implemented"
	return nil
}

// getRootKeyFunc generates a key for mapping a kong root to a string.
// It assumes that the provided configuration root has already been verified with a validation
// function return by validateRootFunc.
func getRootKeyFunc(skipCACerts bool) func(Root) string { _ = "STUB: not implemented"; return nil }

// validateDBMode validates the provided dbMode string.
func validateDBMode(dbMode dpconf.DBMode, skipCACerts bool) error {
	_ = "STUB: not implemented"
	return nil
}

// GetRoots fetches all the configuration roots using the provided kong clients.
func GetRoots(
	ctx context.Context,
	setupLog logr.Logger,
	retries uint,
	retryDelay time.Duration,
	kongClients []*adminapi.Client,
) ([]Root, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Abort if the provided context has been cancelled.
