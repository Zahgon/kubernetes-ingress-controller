package config

import (
	"github.com/samber/mo"
	"github.com/spf13/pflag"
	k8stypes "k8s.io/apimachinery/pkg/types"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/manager/flags"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

type OptionalNamespacedName = mo.Option[k8stypes.NamespacedName]

// Type override to be used with OptionalNamespacedName variables to override their type name printed in the help text.
var nnTypeNameOverride = flags.WithTypeNameOverride[OptionalNamespacedName]("namespaced-name")

// CLIConfig collects all configuration that the controller manager takes from the environment.
type CLIConfig struct {
	// Embed the public managercfg.Config to expose the configuration fields.
	*managercfg.Config

	// See flag definitions in FlagSet(...) for documentation of the fields defined here.
	flagSet *pflag.FlagSet
}

func NewCLIConfig() *CLIConfig { _ = "STUB: not implemented"; return nil }

func (c *CLIConfig) FlagSet() *pflag.FlagSet {
	_ = "STUB: not implemented"

	// bindFlagSet binds the provided CLIConfig to command-line flags.
	return nil
}

func (c *CLIConfig) bindFlagSet() { _ = "STUB: not implemented"; return }

// Logging configurations.

// Kong high-level controller manager configurations.

// TODO: When FallbackConfiguration graduates we should remove the feature gate mention from the help text.
// https://github.com/Kong/kubernetes-ingress-controller/issues/6170

// Default has to be explicitly passed to generate the proper docs. See https://github.com/kubernetes-sigs/controller-runtime/blob/f1c5dd3851ce3df8b4b7830d9b6eae6271f6932d/pkg/cache/cache.go#L146-L151.

// Default has to be explicitly passed to generate the proper docs. See https://github.com/kubernetes-sigs/controller-runtime/blob/f1c5dd3851ce3df8b4b7830d9b6eae6271f6932d/pkg/config/controller.go#L38-L39.

// Kong Admin API configuration.

// Kong Proxy and Proxy Cache configurations

// Kubernetes configurations

// Ingress status

// Kubernetes API toggling.

// Admission Webhook server config

// Diagnostics

// Drain support

// Combined services from different HTTPRoutes

// Feature Gates (see FEATURE_GATES.md).

// SIGTERM or SIGINT signal delay.

// Konnect

// Deprecated flags.
