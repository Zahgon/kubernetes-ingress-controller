package testenv

import (
	"time"

	dpconf "github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/config"
)

// -----------------------------------------------------------------------------
// Dependency manifest reader
// -----------------------------------------------------------------------------

const dependencyFilePath = "../../.github/test_dependencies.yaml"

// GetDependencyVersion returns the version of a dependency specified by the dependency tracker file given a YAML path.
func GetDependencyVersion(path string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// -----------------------------------------------------------------------------
// Testing Helpers for Environment Variables Overrides
// -----------------------------------------------------------------------------

type DBModeDatabase string

const (
	DBModeOff      DBModeDatabase = "off"
	DBModePostgres DBModeDatabase = "postgres"
)

// DBMode indicates the database backend of the test cluster ("off" and "postgres" are supported).
func DBMode() DBModeDatabase { _ = "STUB: not implemented"; return *new(DBModeDatabase) }

// TODO

// KongImage is the Kong image to use in lieu of the default.
func KongImage() string { _ = "STUB: not implemented"; return "" }

// KongTag is the Kong image tag to use in tests.
func KongTag() string { _ = "STUB: not implemented"; return "" }

// KongImageTag is the combined Kong image and tag if both are set, or empty string if not.
func KongImageTag() string { _ = "STUB: not implemented"; return "" }

// ControllerImage is the Kong image to use in lieu of the default.
func ControllerImage() string { _ = "STUB: not implemented"; return "" }

// ControllerTag is the Kong image tag to use in tests.
func ControllerTag() string { _ = "STUB: not implemented"; return "" }

// ControllerImageUpgradeFrom is the repository of controller image to upgrade from in tests upgrading KIC.
func ControllerImageUpgradeFrom() string { _ = "STUB: not implemented"; return "" }

// ControllerTagUpgradeFrom is the tag of controller image to upgrade from in tests upgrading KIC.
func ControllerTagUpgradeFrom() string { _ = "STUB: not implemented"; return "" }

// ControllerImageTag is the combined Controller image and tag if both are set, or empty string if not.
func ControllerImageTag() string { _ = "STUB: not implemented"; return "" }

// KongEffectiveVersion is the effective semver of kong gateway.
// When testing against "nightly" image of kong gateway, we need to set the effective version for parsing semver in chart templates.
func KongEffectiveVersion() string { _ = "STUB: not implemented"; return "" }

const helmChartDependencyPath = "integration.helm.kong"

// KongHelmChartVersion is the 'kong' helm chart version to use in tests.
func KongHelmChartVersion() string { _ = "STUB: not implemented"; return "" }

// KongRouterFlavor returns router mode of Kong in tests. Currently supports:
// - `traditional`
// - `traditional_compatible`.
// - `expressions` (experimental, only for testing expression route related tests).
func KongRouterFlavor() dpconf.RouterFlavor {
	_ = "STUB: not implemented"
	return *new(dpconf.RouterFlavor)
}

// TODO

// KongPullUsername is the Docker username to use for the Kong image pull secret.
func KongPullUsername() string { _ = "STUB: not implemented"; return "" }

// KongPullPassword is the Docker password to use for the Kong image pull secret.
func KongPullPassword() string { _ = "STUB: not implemented"; return "" }

// KongEnterpriseEnabled enables Enterprise-specific tests when set to "true".
func KongEnterpriseEnabled() bool { _ = "STUB: not implemented"; return false }

// ClusterVersion indicates the Kubernetes cluster version to use when
// generating a testing environment (if the cluster was not provided by the
// caller). and allows the caller to provide a specific version.
//
// If no version is provided the default version for the cluster provisioner in
// the testing framework will be used.
func ClusterVersion() string { _ = "STUB: not implemented"; return "" }

// GKEClusterReleaseChannel indicates the GKE cluster release channel to use when
// creating a GKE cluster in tests.
func GKEClusterReleaseChannel() string { _ = "STUB: not implemented"; return "" }

// ClusterProvider indicates the Kubernetes cluster provider.
func ClusterProvider() string { _ = "STUB: not implemented"; return "" }

// ClusterLoadImages loads images into test clusters when set.
func ClusterLoadImages() string { _ = "STUB: not implemented"; return "" }

// See: https://docs.github.com/en/actions/learn-github-actions/variables#default-environment-variables

// GithubServerURL returns a Github server URL from a Github Actions environment.
func GithubServerURL() string { _ = "STUB: not implemented"; return "" }

// GithubRepo returns a Github repository from a Github Actions environment.
func GithubRepo() string { _ = "STUB: not implemented"; return "" }

// GithubRunID returns a Github run ID from a Github Actions environment.
func GithubRunID() string { _ = "STUB: not implemented"; return "" }

// ControllerFeatureGates contains the feature gates that should be enabled
// for test runs in the controller.
// If none specified, we fall back to default values.
func ControllerFeatureGates() string { _ = "STUB: not implemented"; return "" }

// -----------------------------------------------------------------------------
// Environment variables related helpers
// -----------------------------------------------------------------------------

// KeepTestCluster indicates whether the caller wants the cluster created by the test suite
// to persist after the test for inspection. This has a nil effect when an existing cluster
// is provided, as cleanup is not performed for existing clusters.
func KeepTestCluster() string { _ = "STUB: not implemented"; return "" }

// ExistingClusterName indicates whether or not the caller is providing their own cluster for running the tests.
// These need to come in the format <TYPE>:<NAME> (e.g. "kind:<NAME>", "gke:<NAME>", e.t.c.).
func ExistingClusterName() string { _ = "STUB: not implemented"; return "" }

// WaitForClusterDelete indicates whether or not to wait for cluster deletion to complete.
func WaitForClusterDelete() bool { _ = "STUB: not implemented"; return false }

// EnvironmentReadyTimeout returns the amount of time that will be given to wait for the environment
// ready, including all the dependencies (kong, metallb, etc)
// used here to make up a context to pass into environments.WaitForReady to trigger cleanup when timed out.
func EnvironmentReadyTimeout() time.Duration { _ = "STUB: not implemented"; return *new(time.Duration) }

// IsCI indicates whether or not the tests are running in a CI environment.
func IsCI() bool {
	_ = "STUB: not implemented"
	// It's a common convention that e.g. GitHub, GitLab, and other CI providers
	// set the CI environment variable.
	return false
}

// KongLicenseData returns the Kong license data to use in tests.
func KongLicenseData() string { _ = "STUB: not implemented"; return "" }
