package manager

import (
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// NewConfig is used to create a new configuration object with default values. Values can be overridden by passing
// `managercfg.Opt` options.
//
// Note: the default values binding happens in `internal/manager/config` package and this function relies on it. Because
// of that, NewConfig is not implemented in the `pkg/manager/config` package as that would impose a cyclic dependency.
// We might want to move the default values binding to `pkg/manager/config` in the future and implement NewConfig there.
func NewConfig(opts ...managercfg.Opt) (managercfg.Config, error) {
	_ = "STUB: not implemented"
	return *new(managercfg.Config), nil
}

// Override default values with the provided options.

func newDefaultConfig() (managercfg.Config, error) {
	_ = "STUB: not implemented"
	// Set default values relying on CLI flags parsing. This is the only intersection of this package with the CLI.
	return *new(managercfg.Config), nil
}
