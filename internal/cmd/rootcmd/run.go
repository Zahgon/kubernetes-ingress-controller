package rootcmd

import (
	"context"
	"io"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// Run sets up a default stderr logger and starts the controller manager.
func Run(ctx context.Context, c managercfg.Config, output io.Writer) error {
	_ = "STUB: not implemented"
	return nil
}

// Single manager with the same ID.
