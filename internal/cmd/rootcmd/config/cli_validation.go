package config

import (
	"regexp"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// https://github.com/kubernetes-sigs/gateway-api/blob/547122f7f55ac0464685552898c560658fb40073/apis/v1beta1/shared_types.go#L448-L463
var gatewayAPIControllerNameRegex = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*\/[A-Za-z0-9\/\-._~%!$&'()*+,;=:]+$`)

// Validate validates the config. It should be used to validate the config variables' interdependencies.
// When a single variable is to be validated, *FromFlagValue function should be implemented.
func (c *CLIConfig) Validate() error { _ = "STUB: not implemented"; return nil }

// *FromFlagValue functions are used to validate single flag values and set those in CLIConfig.
// They're meant to be used together with ValidatedValue[T] type.

func namespacedNameFromFlagValue(flagValue string) (OptionalNamespacedName, error) {
	_ = "STUB: not implemented"
	return *new(OptionalNamespacedName), nil
}

func metricsAccessFilterFromFlagValue(flagValue string) (managercfg.MetricsAccessFilter, error) {
	_ = "STUB: not implemented"
	return *new(managercfg.MetricsAccessFilter), nil
}

func gatewayAPIControllerNameFromFlagValue(flagValue string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
