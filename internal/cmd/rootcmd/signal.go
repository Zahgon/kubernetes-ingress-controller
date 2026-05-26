package rootcmd

import (
	"context"
	"os"
	"sync"
	"syscall"

	"github.com/go-logr/logr"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

var (
	mutex           sync.Mutex
	shutdownSignals = []os.Signal{os.Interrupt, syscall.SIGTERM}
)

// SetupSignalHandler registers for SIGTERM and SIGINT. A context is returned
// which is canceled on one of these signals. If a second signal is not caught, the program
// will delay for the configured period of time before terminating. If a second signal is caught,
// the program is terminated with exit code 1.
func SetupSignalHandler(ctx context.Context, cfg managercfg.Config, logger logr.Logger) (context.Context, error) {
	_ = "STUB: not implemented"
	// This will prevent multiple signal handlers from being created
	return *new(context.Context), nil
}

// If code in other places has already exited then code below won't
// execute, and hence the os.Exit() will not be called.
// This allows deferred code in other parts of the application to execute.
