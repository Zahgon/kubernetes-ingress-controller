package envtest

import (
	"context"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
)

// StartReconcilers creates a controller manager and starts the provided reconciler
// as its runnable.
// It also adds a t.Cleanup which waits for the manager to exit so that the test
// can be self contained and logs from different tests' managers don't mix up.
func StartReconcilers(ctx context.Context, t *testing.T, scheme *runtime.Scheme, cfg *rest.Config, reconcilers ...controllers.Reconciler) {
	_ = "STUB: not implemented"
	return
}

// This is needed because controller-runtime keeps a global list of controller
// names and panics if there are duplicates.
// This is a workaround for that in tests.
// Ref: https://github.com/kubernetes-sigs/controller-runtime/pull/2902#issuecomment-2284194683

// This wait group makes it so that we wait for manager to exit.
// This way we get clean test logs not mixing between tests.

// NewControllerClient returns a new controller-runtime Client for provided runtime.Scheme and rest.Config.
func NewControllerClient(t *testing.T, scheme *runtime.Scheme, cfg *rest.Config) ctrlclient.Client {
	_ = "STUB: not implemented"
	return *new(ctrlclient.Client)
}
