package util

import (
	"context"
	"os"

	"github.com/go-logr/logr"
	"github.com/kong/kubernetes-testing-framework/pkg/clusters"
	ktfkong "github.com/kong/kubernetes-testing-framework/pkg/clusters/addons/kong"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// logOutput is a file to use for manager log output other than stderr.
var logOutput = os.Getenv("TEST_KONG_KIC_MANAGER_LOG_OUTPUT")

// -----------------------------------------------------------------------------
// Testing Utility Functions - Controller Manager
// -----------------------------------------------------------------------------

// PrepareClusterForRunningControllerManager prepares the provided cluster for running
// the controller manager.
// It creates kong's namespace, deploys its RBAC manifests and CRDs.
func PrepareClusterForRunningControllerManager(
	ctx context.Context,
	cluster clusters.Cluster,
) error {
	_ = "STUB: not implemented"
	return nil
}

// Deploy all RBACs required for testing to the cluster.

// Deploy all CRDs required for testing to the cluster.

// DeployControllerManagerForCluster deploys all the base CRDs needed for the
// controller manager to function, and also runs a copy of the controller
// manager on a provided test cluster.
//
// Controller managers started this way will run in the background in a goroutine:
// The caller must use the provided context.Context to stop the controller manager
// from running when they're done with it.
//
// This accepts both a list of command line flags with arguments as well as config options
// for the manager. The reason for this is that there exist some flags that are
// not exposed via the CLI interface yet like e.g. GracefulShutdownTimeout.
//
// It returns a context cancellation func which will stop the manager and an error.
func DeployControllerManagerForCluster(
	ctx context.Context,
	logger logr.Logger,
	cluster clusters.Cluster,
	kongAddon *ktfkong.Addon,
	additionalFlags []string,
	opts ...managercfg.Opt,
) (func(), error) {
	_ = "STUB: not implemented"
	return nil,

		// Ensure that the provided test cluster has a kongAddon deployed to it.
		nil
}

// determine the proxy admin URL for the Kong Gateway on this cluster:

// create a tempfile to hold the cluster kubeconfig that will be used for the controller
// generate a temporary kubeconfig since we're going to be using the helm CLI

// render all controller manager flag options

// parsing the controller configuration flags
// TODO(czeslavo): we may switch to using managercfg.Config directly instead of relying on CLI flags here.

// run the controller in the background

// SetupLoggers sets up the loggers for the controller manager.
// The controller manager logs needs to be setup before the 30s timeout passes.
// Given the cluster deployment takes time, there is a chance that the timeout
// will pass before the controller manager logs are setup.
// This function can be used to sets up the loggers for the controller manager
// before the cluster deployment.
func SetupLoggers(logLevel string, logFormat string) (logr.Logger, string, error) {
	_ = "STUB: not implemented"
	// construct the config for the logger
	return *new(logr.Logger), "", nil
}

// Prevents controller-runtime from logging
// [controller-runtime] log.SetLogger(...) was never called; logs will not be displayed.
