package kongstate

import (
	"github.com/kong/go-kong/kong"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// getKongPluginOrKongClusterPlugin fetches a KongPlugin or KongClusterPlugin (as fallback) from the store.
// If both don't exist pluginFound is set to false.
func getKongPluginOrKongClusterPlugin(s store.Storer, namespace, name string) (
	kp *configurationv1.KongPlugin,
	kcp *configurationv1.KongClusterPlugin,
	pluginFound bool,
	err error,
) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

// If KongPlugin is not found, try to fetch KongClusterPlugin.

// Both KongPlugin and KongClusterPlugin are not found.

func kongPluginFromK8SClusterPlugin(
	s store.Storer,
	k8sPlugin configurationv1.KongClusterPlugin,
) (Plugin, error) {
	_ = "STUB: not implemented"
	return *new(Plugin), nil
}

func protocolsToStrings(protocols []configurationv1.KongProtocol) (res []string) {
	_ = "STUB: not implemented"
	return nil
}

func kongPluginFromK8SPlugin(
	s store.Storer,
	k8sPlugin configurationv1.KongPlugin,
) (Plugin, error) {
	_ = "STUB: not implemented"
	return *new(Plugin), nil
}

var rawPatchPattern = `[{"op":"%s","path":"%s","value":%s}]`

type JSONPatchOp string

var (
	JSONPatchOpAdd     JSONPatchOp = "add"
	JSONPatchOpReplace JSONPatchOp = "replace"
)

func applyJSONPatchFromNamespacedSecretRef(s SecretGetter, raw []byte, path string, namespace string, secretName string, key string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// JSON patch (RFC6902) specifies the behavior of applying "add" on root,
// but because the jsonpatch package could not do "add" on root path (path=""),
// we have to use "replace" op on root to set the entire content of document if patch is on root path.
// https://github.com/evanphx/json-patch/issues/188

// Set EnsurePathExistsOnAdd to true for adding to subpaths to a non-existing path, e.g:
// Apply {"op":"add","path":"/add/headers","value":[{"h1":"v1"},{"h2":"v2"}]} on `{}`.

// RawConfigurationWithPatchesToConfiguration converts config and add patches from configPatches of KongPlugin.
func RawConfigurationWithPatchesToConfiguration(
	s SecretGetter, namespace string,
	rawConfig apiextensionsv1.JSON,
	patches []configurationv1.ConfigPatch,
) (kong.Configuration, error) {
	_ = "STUB: not implemented"
	return *new(kong.Configuration), nil
}

// In case the config is empty, we need to initialize it to an empty
// JSON object so that the patches can be applied.

// apply patches

// RawConfigurationWithNamespacedPatchesToConfiguration converts config and add patches from configPatches of KongClusterPlugin.
func RawConfigurationWithNamespacedPatchesToConfiguration(
	s SecretGetter,
	rawConfig apiextensionsv1.JSON,
	patches []configurationv1.NamespacedConfigPatch,
) (kong.Configuration, error) {
	_ = "STUB: not implemented"
	return *new(kong.Configuration), nil
}

// In case the config is empty, we need to initialize it to an empty
// JSON object so that the patches can be applied.

// NamespacedSecretToConfiguration fetches specified value from given namespace, secret and key,
// then parse the value to Kong plugin configurations.
// Exported primarily to be used in admission validators.
func NamespacedSecretToConfiguration(
	s SecretGetter,
	reference configurationv1.NamespacedSecretValueFromSource) (
	kong.Configuration, error,
) {
	_ = "STUB: not implemented"
	return *new(kong.Configuration), nil
}

type SecretGetter interface {
	GetSecret(namespace, name string) (*corev1.Secret, error)
}

// SecretToConfiguration fetches specified value from secret and key in the namespace,
// then parse the value to Kong plugin configurations.
// Exported primarily to be used in admission validators.
func SecretToConfiguration(
	s SecretGetter,
	reference configurationv1.SecretValueFromSource, namespace string) (
	kong.Configuration, error,
) {
	_ = "STUB: not implemented"
	return *new(kong.Configuration), nil
}

// plugin is a intermediate type to hold plugin related configuration.
type plugin struct {
	Name   string
	Config kong.Configuration

	RunOn        string
	Ordering     *kong.PluginOrdering
	InstanceName string
	Disabled     bool
	Protocols    []string
	Tags         []*string
}

func (p plugin) toKongPlugin() kong.Plugin { _ = "STUB: not implemented"; return *new(kong.Plugin) }

type RelatedEntitiesRef struct {
	Services  []*Service
	Routes    []*Route
	Consumers []*Consumer
}

type PluginRelatedEntitiesRefs struct {
	RelatedEntities      map[string]RelatedEntitiesRef
	RouteAttachedService map[string]*Service
}

func (p *Plugin) SanitizedCopy() Plugin {
	_ = "STUB: not implemented"
	return *

	// Replace all config values with a redaction marker.
	new(Plugin)
}
