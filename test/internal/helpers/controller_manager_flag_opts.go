package helpers

type ControllerManagerOpt func([]string) []string

// ControllerManagerOptAdditionalWatchNamespace adds the provided namespace to
// controller manager's watch namespaces if it's not there yet.
func ControllerManagerOptAdditionalWatchNamespace(ns string) ControllerManagerOpt {
	_ = "STUB: not implemented"
	return *new(ControllerManagerOpt)
}

// Check if watch namespace is set at all.

// If it isn't then append new watch namespace flag with the provided namespace.

// If it is, then check the existing value (split by a comma) if it's in the list.

// Replace the existing value with the new one.

// ControllerManagerOptFlagUseLastValidConfigForFallback sets --use-last-valid-config-for-fallback
// controller manager flag.
func ControllerManagerOptFlagUseLastValidConfigForFallback() ControllerManagerOpt {
	_ = "STUB: not implemented"
	return *new(ControllerManagerOpt)
}
