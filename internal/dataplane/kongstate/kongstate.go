package kongstate

import (
	"github.com/blang/semver/v4"
	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	corev1 "k8s.io/api/core/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configurationv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1alpha1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/failures"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util/rels"
)

// KongState holds the configuration that should be applied to Kong.
type KongState struct {
	Services       []Service
	Upstreams      []Upstream
	Certificates   []Certificate
	CACertificates []kong.CACertificate
	Licenses       []License
	Plugins        []Plugin
	Consumers      []Consumer
	ConsumerGroups []ConsumerGroup
	Vaults         []Vault

	CustomEntities map[string]*KongCustomEntityCollection
}

// SanitizedCopy returns a shallow copy with sensitive values redacted best-effort.
func (ks *KongState) SanitizedCopy(uuidGenerator util.UUIDGenerator) *KongState {
	_ = "STUB: not implemented"
	return nil
}

func (ks *KongState) FillConsumersAndCredentials(
	_ logr.Logger,
	s store.Storer,
	failuresCollector *failures.ResourceFailuresCollector,
) {
	_ = "STUB: not implemented"
	return
}

// build consumer index

// This is now enforce that the CRD level but we're keeping this just for those
// rare cases where the CRD Validation Expressions are disabled.

// Get consumer groups

// try the label first. if it's present, no need to check the field

// TODO populate these based on schema from Kong
// and remove this workaround

// TODO this is a credential type-agnostic mutation that should only apply to Oauth2 credentials.
// However, the credential-specific code after deals only in interface{}s, and we can't fix individual
// keys. To handle this properly we'd need to refactor the types used in all following code.

// add a translation error here to tell that parsing hash_secret failed.

// ttl is a field that only appears in keyAuth credentials and has int type.
// Same as above, we cannot fix individual keys after translated to credConfig.

// add a translation error here to tell that parsing TTL failed.

// Detect credential conflicts, push failures for them, and remove the consumers that have conflicts.

// Push the failure for the credential Secret first.

// Check if the consumer is still in the index...

// If it's not, it's already been removed, and we can skip this step.

// ...if it is, push the failure for the KongConsumer and remove it from the index.

// populate the consumer in the state

func (ks *KongState) FillConsumerGroups(_ logr.Logger, s store.Storer) {
	_ = "STUB: not implemented"
	return
}

// servicesAsObjects returns a corev1.Service as a client.Object. It's used as a helper with lo.Map to return something
// acceptable to functions that accept multiple client.Objects, since simply expanding the Service slice results in a
// compiler error.
func servicesAsObjects(svc *corev1.Service, _ int) client.Object {
	_ = "STUB: not implemented"
	return *new(client.Object)
}

func (ks *KongState) FillOverrides(
	logger logr.Logger,
	s store.Storer,
	failuresCollector *failures.ResourceFailuresCollector,
	kongVersion semver.Version,
) {
	_ = "STUB: not implemented"
	return
}

// Services

// Routes

// Routes, opposed to Services, are not validated in their override method therefore we have no error check here.
// Routes nested under Services here do not include their original parent object info in kongstate. Translators
// convert this into a util.K8sObjectInfo, which includes name/namespace/GVK as strings. Unfortunately we can't
// really convert this into a client.Object for use with the failures collector, and plumbing the original object
// down into the kongstate.Route copy looked a bit annoying. Protocol validation for routes instead lives in the
// HTTPRoute and Ingress translators (these may override to ws/wss, whereas the others are expected to derive
// their protcol from the resource type alone).

func (ks *KongState) FillUpstreamOverrides(
	s store.Storer,
	logger logr.Logger,
	failuresCollector *failures.ResourceFailuresCollector,
	kongVersion semver.Version,
) {
	_ = "STUB: not implemented"
	return
}

// In case `konghq.com/override` annotation is set on any of the services, we should log a deprecation error.

// compareKongVault compares two `KongVault`s when they have the same `spec.prefix`.
// When 2 or more KongVaults have the same prefix, only one of them is translated.
// It returns true when v1 has higher priority then v2, by the following order:
// - The one created earlier (earlier `creationTimestamp`) takes precedence.
// - If the creationTimestamp equals, the one with smaller lexical order (`<` for strings) takes precedence.
func compareKongVault(v1, v2 *configurationv1alpha1.KongVault) bool {
	_ = "STUB: not implemented"
	return false
}

// None of them can be seen created before the other (equal or not comparable), compare by lexical order of name.

func (ks *KongState) FillVaults(
	logger logr.Logger,
	s store.Storer,
	failuresCollector *failures.ResourceFailuresCollector,
) {
	_ = "STUB: not implemented"
	// List all vaults and reject the KongVaults with duplicate prefix to prevent invalid Kong configuration generated.
	return
}

// ok == true, which means we have KongVaults with same spec.prefix

// the one already in the map has higher priority, the current KongVault is rejected.

// the current vault has the higher priority, the existing one is rejected and taken out of the map.

type NamespacedKongPlugin struct {
	Namespace string
	Name      string
}

func (ks *KongState) getPluginRelations(
	cacheStore store.Storer, log logr.Logger, failuresCollector *failures.ResourceFailuresCollector,
) map[string]rels.ForeignRelations {
	_ = "STUB: not implemented"
	// KongPlugin key (KongPlugin's name:namespace) to corresponding associations
	return nil
}

// There are 2 types of KongPlugin references: local and remote.
// A local reference is one where the KongPlugin is in the same namespace as the referrer.
// A remote reference is one where the KongPlugin is in a different namespace.
// By default a KongPlugin is considered local.
// If the plugin has a namespace specified, it is considered remote.
//
// The referrer is the entity that the KongPlugin is associated with.
//
// Code in buildPlugins() will combine plugin associations into
// multi-entity plugins within the local namespace

// pretend we have a full Ingress struct for reference checks.
// REVIEW: we only need an object to carry type meta and object meta here, maybe we should create some other types of virtual object here?

// Fill the actual type of the object for reference checks.

// Either Custom ID or username has to be filled so this shouldn't
// happen but let's log here just in case.

type pluginReference struct {
	Referrer  client.Object
	Namespace string
	Name      string
}

func buildPlugins(
	logger logr.Logger,
	s store.Storer,
	failuresCollector *failures.ResourceFailuresCollector,
	pluginRels map[string]rels.ForeignRelations,
) []Plugin {
	_ = "STUB: not implemented"
	return nil
}

// For non-existing plugin push failure K8s Events for all K8s object that reference it.

// ID is populated because that is read by decK and in_memory translator too

// instance_name must be unique. Using the same KongPlugin on multiple resources will result in duplicates
// unless we add some sort of suffix.

// in the unlikely event of a short hash collision, use the full one

// global plugins have no instance_name transform as they can only be applied once

func globalKongClusterPlugins(logger logr.Logger, s store.Storer) ([]Plugin, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// keep track of duplicate
// TODO respect the oldest CRD
// Current behavior is to skip creating the plugin but in case
// of duplicate plugin definitions, we should respect the oldest one
// This is important since if a user comes in to k8s and creates a new
// CRD, the user now deleted an older plugin

// empty pluginName skip it

func (ks *KongState) FillPlugins(
	log logr.Logger,
	s store.Storer,
	failuresCollector *failures.ResourceFailuresCollector,
) {
	_ = "STUB: not implemented"
	return
}

// FillIDs iterates over the KongState and fills in the ID field for each entity
// that supports the FillID method (these are Service, Route, Consumer and Consumer
// Group). It makes their IDs deterministic, enabling their correct identification
// in external systems (e.g. Konnect Analytics).
// The workspace parameter is used for guarantee that the ID is unique across all workspaces,
// as required by Kong gateway.
func (ks *KongState) FillIDs(logger logr.Logger, workspace string) {
	_ = "STUB: not implemented"
	return
}

// maybeLogKongIngressDeprecationError iterates over services and logs a deprecation error if a service
// is annotated with `konghq.com/override` annotation.
func maybeLogKongIngressDeprecationError(logger logr.Logger, services []*corev1.Service) {
	_ = "STUB: not implemented"
	return
}

// If both `konghq.com/override` and `konghq.com/upstream-policy` are set, we should log a more specific error.

// In case it's just `konghq.com/override` set, we should log a deprecation error.

// getServiceIDFromPluginRels returns the ID of the services which a plugin refers to in RelatedEntitiesRef.
// It fills the IDs of services directly referred, and IDs of services where referred routes attaches to.
func getServiceIDFromPluginRels(
	log logr.Logger, rer RelatedEntitiesRef, routeAttachedService map[string]*Service, workspace string,
) []rels.FR {
	_ = "STUB: not implemented"
	// Return IDs of directly referred services.
	return nil
}

// Returns IDs of services where the referred routes attaches.

// getPluginRelatedEntitiesRef gets services/routes/consumers referred by each plugin and returns the pointer to them.
// It is for the custom entities to fill the IDs of the referred entities into their "foreign" fields.
// It basically does the same thing as getPluginRelations but stores the pointers
// because we need to call the FillID method of the entities to fetch the ID,
// as Kong gateway requires IDs in the "foreign" fields (not other identifiers such as name.)
//
// TODO: refactor the building of plugin related entities and share the result between here and building plugins:
// https://github.com/Kong/kubernetes-ingress-controller/issues/6115
func (ks *KongState) getPluginRelatedEntitiesRef(
	cacheStore store.Storer, log logr.Logger, failuresCollector *failures.ResourceFailuresCollector,
) PluginRelatedEntitiesRefs {
	_ = "STUB: not implemented"
	return *new(PluginRelatedEntitiesRefs)
}

// Pretend we have a full Ingress struct for reference checks.

// Fill the actual type of the object for reference checks.

// For some entities, we need to find the referred service via route
// but the `Service` field of translated routes are empty because we do not want the field to appear in final declarative config.
// So we need to maintain a map from route name to service to find the service object.

type referredPluginNotAllowedError struct {
	pluginReference gatewayapi.PluginLabelReference
}

func (e referredPluginNotAllowedError) Error() string { _ = "STUB: not implemented"; return "" }

func extractReferredPluginNamespaceIfAllowed(
	log logr.Logger, cacheStore store.Storer, referrer client.Object, plugin k8stypes.NamespacedName,
) (string, error) {
	_ = "STUB: not implemented"
	// There are 2 types of KongPlugin references: local and remote.
	// A local reference is one where the KongPlugin is in the same namespace as the referrer.
	// A remote reference is one where the KongPlugin is in a different namespace.
	// By default a KongPlugin is considered local.
	// If the plugin has a namespace specified, it is considered remote.
	//
	// The referrer is the entity that the KongPlugin is associated with.
	return "", nil
}

// remote KongPlugin, permitted if ReferenceGrant allows.

func isRemotePluginReferenceAllowed(log logr.Logger, s store.Storer, r pluginReference) error {
	_ = "STUB: not implemented"
	// remote plugin. considered part of this namespace if a suitable ReferenceGrant exists
	return nil
}

// TODO https://github.com/Kong/kubernetes-ingress-controller/issues/6000
// Our reference checking code wasn't originally designed to handle multiple object types and relationships and
// wasn't designed with much guidance for future usage. It expects something akin to the BackendRef section of an
// HTTPRoute or similar, since that's what it was originally designed for. A future simplified model should probably
// work with source and target client.Object resources derived from the particular resources' reference specs, as
// those reference formats aren't necessarily consistent. We should possibly push for a standard upstream utility as
// part of https://github.com/kubernetes/enhancements/issues/3766 if it proceeds further, as this is can be difficult
// to wrap your head around when deep in the code that's checking an individual use case. A standard model for "these
// are the inputs and outputs for a reference grant check, derive them from your spec" should help avoid inconsistency
// in check implementation.

// we don't have a full plugin resource here for the grant checker, so we build a fake one with the correct
// name and namespace.

// Because we should check whether it is allowed to refer FROM the referrer TO the plugin here,
// we should put the referrer on the "target" and the plugin on the "backendRef".
