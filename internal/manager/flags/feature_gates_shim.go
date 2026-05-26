package flags

import (
	"github.com/spf13/pflag"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// NewMapStringBoolForFeatureGatesWithDefaults takes a pointer to a FeatureGates (map[string]bool) and returns the
// MapStringBool flag parsing shim for that map which populates it with defaults feature gates in case of missing keys.
func NewMapStringBoolForFeatureGatesWithDefaults(m *managercfg.FeatureGates) *FeatureGatesVar {
	_ = "STUB: not implemented"
	return nil
}

// For nil it never returns an error.

type FeatureGatesVar struct {
	fg *managercfg.FeatureGates
}

var _ pflag.Value = &FeatureGatesVar{}

func (f *FeatureGatesVar) Set(value string) error { _ = "STUB: not implemented"; return nil }

func (f *FeatureGatesVar) Type() string { _ = "STUB: not implemented"; return "" }

func (f *FeatureGatesVar) String() string { _ = "STUB: not implemented"; return "" }
