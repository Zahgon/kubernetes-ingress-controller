package logging

import (
	"io"

	"github.com/go-logr/logr"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// SetupLoggers sets up the loggers for the controller manager.
func SetupLoggers(c managercfg.Config, output io.Writer) (logr.Logger, error) {
	_ = "STUB: not implemented"
	return *new(logr.Logger), nil
}

// It's specific for the Kong Ingress Controller.

// Disable deck's per-change diff output

// Prevents controller-runtime from logging
// [controller-runtime] log.SetLogger(...) was never called; logs will not be displayed.
