package object

import (
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type (
	gvk string
)

type objectConfigurationStatus struct {
	generation int64
	succeeded  bool
}

type ConfigurationStatus string

const (
	ConfigurationStatusSucceeded ConfigurationStatus = "Succeeded"
	ConfigurationStatusFailed    ConfigurationStatus = "Failed"
	ConfigurationStatusUnknown   ConfigurationStatus = "Unknown"
)

// ConfigurationStatusSet is a de-duplicate set to store the configure status
// (succeeded, failed, unknown) of kubernetes objects.
type ConfigurationStatusSet struct {
	store map[gvk]map[k8stypes.NamespacedName]objectConfigurationStatus
}

func NewConfigurationStatusSet() *ConfigurationStatusSet { _ = "STUB: not implemented"; return nil }

func (s *ConfigurationStatusSet) Insert(obj client.Object, succeeded bool) {
	_ = "STUB: not implemented"
	return
}

func (s *ConfigurationStatusSet) Get(obj client.Object) ConfigurationStatus {
	_ = "STUB: not implemented"
	return *new(ConfigurationStatus)
}

// if the object generation is newer than the generation of current configuration,
// the latest specification of the object may still not configured on Kong gateway, so "Unknown" is returned.
