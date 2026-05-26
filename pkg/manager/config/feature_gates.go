package config

const (
	// DocsURL provides a link to the documentation for feature gates in the KIC repository.
	DocsURL = "https://github.com/Kong/kubernetes-ingress-controller/blob/main/FEATURE_GATES.md"
)

type FeatureGates map[string]bool

// NewFeatureGates creates FeatureGates from the given feature gate map, overriding the default settings.
func NewFeatureGates(featureGates map[string]bool) (FeatureGates, error) {
	_ = "STUB: not implemented"
	// generate a map of feature gates by string names to their controller enablement
	return *new(FeatureGates), nil
}

// override the default settings

// KongCustomEntity requires FillIDs to be enabled, because custom entities requires stable IDs to fill in its "foreign" fields.

func (fg FeatureGates) Enabled(feature string) bool { _ = "STUB: not implemented"; return false }
