package subtranslator

import (
	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	k8stypes "k8s.io/apimachinery/pkg/types"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util"
)

// HTTPRoutesTranslationResult is the result of translating HTTPRoutes to Kong gateway services.
// It includes the kongstate services indexed by the Kong gateway service name
// and translation errors happened on each HTTPRoute to generate TranslationFailure events.
type HTTPRoutesTranslationResult struct {
	ServiceNameToKongstateService    map[string]kongstate.Service
	HTTPRouteNameToTranslationErrors map[k8stypes.NamespacedName][]error
}

type splitHTTPRouteMatchesWithPrioritiesGroupedByRule map[string][]SplitHTTPRouteMatchToKongRoutePriority

// TranslateHTTPRouteToKongstateServiceOptions is the set of options to translate HTTPRoutes to kongstate services.
type TranslateHTTPRouteToKongstateServiceOptions struct {
	CombinedServicesFromDifferentHTTPRoutes bool
	ExpressionRoutes                        bool
	SupportRedirectPlugin                   bool
}

// TranslateHTTPRoutesToKongstateServices translates a set of HTTPRoutes to kongstate services,
// and collect the translation errors in the process of translating.
func TranslateHTTPRoutesToKongstateServices(
	logger logr.Logger,
	storer store.Storer,
	routes []*gatewayapi.HTTPRoute,
	options TranslateHTTPRouteToKongstateServiceOptions,
) HTTPRoutesTranslationResult {
	_ = "STUB: not implemented"
	return *new(HTTPRoutesTranslationResult)
}

// When feature flag expression routes is enabled, we need first split the matches and assign priorities to them
// to set proper priorities to the translated Kong routes for satisfying the specification of priorities of HTTPRoute matches:
// https://gateway-api.sigs.k8s.io/reference/spec/#gateway.networking.k8s.io/v1.HTTPRouteRule

// Sort the rules according to the namespace, name and rule number to guarantee a fixed order.

// Set translation errors for involved HTTPRoutes on failure of translation.

// groupRulesFromHTTPRoutesByKongServiceName groups rules from HTTPRoutes into groups of rules, where each rule group
// is translated to a Kong service, and assigns a translated Kong state service name to the rule groups.
// If combinedServicesFromDifferentHTTPRoutes is true, it groups rules from different HTTPRoutes in the same namespace.
// Otherwise, it only groups rules from the same HTTPRoute.
func groupRulesFromHTTPRoutesByKongServiceName(
	routes []*gatewayapi.HTTPRoute,
	combinedServicesFromDifferentHTTPRoutes bool,
) map[string][]httpRouteRuleMeta {
	_ = "STUB: not implemented"
	// If we enabled combined service from different HTTPRoutes, we group rules sharing the same backendRefs
	// from all HTTPRoutes in the same namespace, and generate the Kong service name by backends.
	return nil
}

// Otherwise, we still group rules in the same HTTPRoute sharing the same backends,
// and generate the service name by the namespace and name of HTTPRoute and index of the first rule.

// Since the grouping keeps the order of rules in each group, the first rule in each group should be the rule
// with the smallest index in the original HTTPRoute in the same group.

func httpBackendRefsToBackendRefs(httpBackendRef []gatewayapi.HTTPBackendRef, parentRoute *gatewayapi.HTTPRoute) []gatewayapi.BackendRef {
	_ = "STUB: not implemented"
	return nil
}

type TranslateHTTPRouteRulesToKongRouteOptions struct {
	ExpressionRoutes      bool
	SupportRedirectPlugin bool
	// Protocols is the list of Kong route protocols to set on translated routes.
	// When empty, it relies on Kong Gateway defaults.
	Protocols []*string
}

// translateHTTPRouteRulesMetaToKongstateService translates a set of rules sharing the same backends to a `kongstate.Service`.
// The rules should be grouped before calling and the service name should be specified.
func translateHTTPRouteRulesMetaToKongstateService(
	logger logr.Logger,
	storer store.Storer,
	serviceName string,
	rulesMeta []httpRouteRuleMeta,
	matchesWithPriorities []SplitHTTPRouteMatchToKongRoutePriority,
	options TranslateHTTPRouteRulesToKongRouteOptions,
) (kongstate.Service, error) {
	_ = "STUB: not implemented"
	// Derive protocols from Gateway listeners referenced by the HTTPRoutes in this rule group.
	// This is computed here (once per service group) and threaded down to route generation.
	return *new(kongstate.Service), nil
}

// Fill in the common fields of the kongstate.Service.

// Extract reference grants for checking if reference of backends in another namespace is allowed.
// Since all RuleMeta grouped here are from HTTPRoutes in the same namespace, it is OK to use the parent HTTPRoute of the first rule as the representative.

// generate backends from the backendRefs. The rules should share the same backend ref despite that we do not support filters per backend yet.

// set the metadata of the kong state service to point to the first HTTPRoute.

// In the context of the gateway API conformance tests, if there is no service for the backend,
// the response must have a status code of 500. Since The default behavior of Kong is returning 503
// if there is no backend for a service, we inject a plugin that terminates all requests with 500
// as status code.

// applyTimeoutToServiceFromHTTPRouteRule applies timeouts from HTTPRoute to the service.
// If the service is translated from multiple rules, the timeout from the last rule which has specific timeout will be applied to the service in the loop.

// applyTimeoutToServiceFromHTTPRouteRule applies timeout on the translated Kong service from the timeout settings in the rule.
func applyTimeoutToServiceFromHTTPRouteRule(svc *kongstate.Service, rule gatewayapi.HTTPRouteRule) {
	_ = "STUB: not implemented"
	return
}

// We ignore the error here because the rule.Timeouts.BackendRequest is validated
// to be a strict subset of Golang time.ParseDuration so it should never happen

// if the backendRequestTimeout is the same as the default timeout, we don't need to apply it to the service.

// getHTTPRouteHostnamesAsSliceOfStringPointers translates the hostnames defined
// in an HTTPRoute specification into a []*string slice, which is the type required
// by kong.Route{}.
func getHTTPRouteHostnamesAsSliceOfStringPointers(httproute *gatewayapi.HTTPRoute) []*string {
	_ = "STUB: not implemented"
	return nil
}

// translateHTTPRouteRulesMetaToKongstateRoutes translate the matches and filters under the rules sharing the same backends
// to list of kongstate.Route.
func translateHTTPRouteRulesMetaToKongstateRoutes(
	rulesMeta []httpRouteRuleMeta,
	options TranslateHTTPRouteRulesToKongRouteOptions,
) ([]kongstate.Route, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Group the matches for each rule. Then aggregate the matches eligible for the consolidation
// into a single match group.

// There is a rule that has no matches, which means we should generate a route to match only hostnames for the rule
// or a catch-all match when hostname is empty.

// Since we have grouped matches by their parent routes, all the matches in the same group are from the same HTTPRoute.

// Since the grouped matches here are from the same HTTPRoute, it is OK to use the hostnames from the first HTTPRoute.

// Sort the routes by name to produce a stable order.

// extractUniqueHTTPRoutes extracts unique HTTPRoutes in a grouped list of HTTPRouteRuleMeta.
func extractUniqueHTTPRoutes(rulesMeta []httpRouteRuleMeta) []*gatewayapi.HTTPRoute {
	_ = "STUB: not implemented"
	return nil
}

func translateToKongRouteName(matchesMeta httpRouteMatchMetaList, namespace string, name string) string {
	_ = "STUB: not implemented"
	// This should never happen, as we validate for the number of matches in the translator,
	// but just in case anything changes in the future to avoid panics.
	return ""
}

// Matches are guaranteed to retain their order, so we can use the first one.

func groupRulesByBackendRefs(ruleEntries []httpRouteRuleMeta) map[string][]httpRouteRuleMeta {
	_ = "STUB: not implemented"
	return nil
}

// groupRulesByFilter groups the rules by their filters.
// The filters are grouped by deep equality, key being the numeric index.
// The elements in the groups have the order of the original slice, but the groups themselves are not ordered.
func groupRulesByFilter(ruleEntries []httpRouteRuleMeta) map[string][]httpRouteRuleMeta {
	_ = "STUB: not implemented"
	return nil
}

// groupSliceByKeyFn groups a slice by a key function. The elements in the groups
// have the order of the original slice, but the groups themselves are not ordered.
func groupSliceByKeyFn[T any](vals []T, keyFn func(val T) string) map[string][]T {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// HttpRoute Translation - Private - Metadata
// -----------------------------------------------------------------------------

type httpRouteRuleMeta struct {
	Rule        gatewayapi.HTTPRouteRule
	RuleNumber  int
	parentRoute *gatewayapi.HTTPRoute
}

// getHTTPBackendRefsKey computes a key from a list of backendRefs.
// The order of backedRefs is not important.
func (m httpRouteRuleMeta) getHTTPBackendRefsKey() string { _ = "STUB: not implemented"; return "" }

func (m httpRouteRuleMeta) getRuleKey() string { _ = "STUB: not implemented"; return "" }

// getFiltersKey computes a key from a list of filters.
// The order of the filters is not important.
func (m httpRouteRuleMeta) getFiltersKey() string { _ = "STUB: not implemented"; return "" }

// getKongServiceNameByBackendRefs generates service name based on rule's backendRefs and the namespace of the parent HTTPRoute
// to group rules with same backends and from HTTPRoutes in the same namespace to the same Kong service.
// Grouping by namespace of parent HTTPRoute is required, because HTTPRoute from different namespaces may have different reference grants
// to backends in different namespaces, thus the same backend may have different validity in HTTPRoutes from different namespaces.
// The Kong service name is composed by sorted identifier of each backend of the rule, including:
// - namespace (filled from parent HTTPRoute if not given in the rule's backend ref, for sorting)
// - name
// - port number (if exists)
// - weight (if exists)
// Theoretically this can produce a name with at most 5389 characters:
//   - For a backend, maxLen(namespace)=63, maxLen(name) = 253, maxLen(port) = 5, maxLen(weight) = 7,
//     so max length of a single backend is 63+1+253+1+5+1+7=331.
//   - A rule can contain at most 16 backends, so the part from backends can have at most 331*16+15=5311 chars.
//   - A namespace can have at most 63 chars, so the max length of prefix before backends is 9+1+63+1+3+1=78.
//   - So the maximum possible total length is 5311+78=5389 characters.
//
// We do not want to generate a too long service name, so we trim the name if the length generated name exceeds the limit (511 chars).
func (m httpRouteRuleMeta) getKongServiceNameByBackendRefs() string {
	_ = "STUB: not implemented"
	return ""
}

// The host of service cannot end with `.`, so we append a `_` for rules with empty backends.

// We only support `Service`s as backends of `HTTPRoute` for now,
// so we do not need to check for groups and kinds for backendRefs.

// Sort the backend names to guarantee that the same set of backend {namespace, name, port, weight}
// generates the same name.

// If the length of the generated service name exceeds the limit, we trim the service name by only keeping the first backend
// and append the `combined.<hash>` suffix to prevent conflicts, where hash is the SHA256 digest of the original name.

// We have already returned when there are no backends in the rule, so it is safe to use backendNames[0].

func (m *httpRouteRuleMeta) matches() httpRouteMatchMetaList {
	_ = "STUB: not implemented"
	return *new(httpRouteMatchMetaList)
}

type httpRouteMatchMeta struct {
	Match *gatewayapi.HTTPRouteMatch
	// OptionalNamedRouteRule represents RouteName - an optional name
	// of the particular route that can be defined in the K8s HTTPRoute,
	// https://gateway-api.sigs.k8s.io/geps/gep-995/#api.
	OptionalRouteRuleName string
	RuleNumber            int
	MatchNumber           int
	parentRoute           *gatewayapi.HTTPRoute
}

// getKey computes a key from an HTTPRouteMatch. Two HTTPRouteMatches will generate the same key if their
// parent HTTPRoute, methods, headers, and query parameters are identical.
// HTTPRouteMatches with the same key can be combined into a single Kong route.
func (m httpRouteMatchMeta) getKey() string {
	_ = "STUB: not implemented"
	// Per the HTTPHeader definition at https://gateway-api.sigs.k8s.io/references/spec/#gateway.networking.k8s.io%2fv1beta1.HTTPHeader
	//
	// Name is the name of the HTTP Header to be matched. Name matching MUST be
	// case insensitive. (See https://tools.ietf.org/html/rfc7230#section-3.2).
	//
	// If multiple entries specify equivalent header names, only the first
	// entry with an equivalent name MUST be considered for a match. Subsequent
	// entries with an equivalent header name MUST be ignored. Due to the
	// case-insensitivity of header names, "foo" and "Foo" are considered
	// equivalent.
	return ""
}

// According to the spec of HTTPQueryParamMatch:
//
// If multiple entries specify equivalent query param names, only the first
// entry with an equivalent name MUST be considered for a match. Subsequent
// entries with an equivalent query param name MUST be ignored.
//

type httpRouteMatchMetaList []httpRouteMatchMeta

func (l httpRouteMatchMetaList) httpRouteMatches() (
	matches []gatewayapi.HTTPRouteMatch, optionalNamedRouteRules []string,
) {
	_ = "STUB: not implemented"
	return nil, nil
}

// -----------------------------------------------------------------------------
// HttpRoute Translation - Private - Backend Cache
// -----------------------------------------------------------------------------

// HTTPRouteRuleCacheByServiceName is the cache to store HTTP rules that are translated to the same Kong gateway service
// grouped by the name of the Kong gateway service.
type HTTPRouteRuleCacheByServiceName struct {
	// ruleGroups is the map from the generated service name to the list of HTTPRoute rules that has the same backends
	// and will be translated to the Kong gateway service with the name.
	ruleGroups map[string][]httpRouteRuleMeta
}

// newHTTPRouteRuleCacheByServiceName creates an empty HTTPRouteRuleCacheByServiceName.
func newHTTPRouteRuleCacheByServiceName() *HTTPRouteRuleCacheByServiceName {
	_ = "STUB: not implemented"
	return nil
}

// addRule adds a rule to the group in the cache with the same target Kong service name.
func (c *HTTPRouteRuleCacheByServiceName) addRule(r httpRouteRuleMeta) {
	_ = "STUB: not implemented"
	return
}

// getSortedItemsString returns a string representation of a list of items,
// sorted by their string representation. The items are required to be
// to be JSON marshalable.
func getSortedItemsString[T any](items []T) string { _ = "STUB: not implemented"; return "" }

// mustMarshalJSON marshals the given object to JSON or returns an empty string if it fails.
// It's a developer error if the object cannot be marshaled to JSON.
// The functions using this, should be calling it with a struct that is known to be marshalable.
func mustMarshalJSON[T any](val T) string { _ = "STUB: not implemented"; return "" }

// GenerateKongRoutesFromHTTPRouteMatches converts an HTTPRouteMatches to a slice of Kong Route objects with traditional routes.
// This function assumes that the HTTPRouteMatches share the query params, headers and methods.
func GenerateKongRoutesFromHTTPRouteMatches(
	routeName string,
	matches []gatewayapi.HTTPRouteMatch,
	filters []gatewayapi.HTTPRouteFilter,
	ingressObjectInfo util.K8sObjectInfo,
	hostnames []*string,
	tags []*string,
	options TranslateHTTPRouteRulesToKongRouteOptions,
) ([]kongstate.Route, error) {
	_ = "STUB: not implemented"
	return nil,

		// it's acceptable for an HTTPRoute to have no matches in the rulesets,
		// but only backends as long as there are hostnames. In this case, we
		// match all traffic based on the hostname and leave all other routing
		// options default.
		// for rules with no hostnames, we generate a "catch-all" route for it.
		nil
}

// convert header matching from HTTPRoute to Route format

// stripPath needs to be disabled by default to be conformant with the Gateway API

// Check if the route has a RequestRedirect or URLRewrite with non-nil ReplacePrefixMatch - if it does, we need to
// generate a route for each match as the path is used to modify routes and generate plugins.

// In the case of URLRewrite with non-nil ReplacePrefixMatch, we rely on a CEL validation rule that disallows
// rules with multiple matches if the URLRewrite filter is present. We can be certain that if the filter is
// present, there is at most only one match. Based on that, we can determine the path from the first match.
// See: https://github.com/kubernetes-sigs/gateway-api/blob/29e68bffffb9af568e35545305d78d0001a1a0f7/apis/v1/httproute_types.go#L131

// If the redirect filter has not been set, we still need to set the route plugins.

func generateKongstateHTTPRoute(routeName string, ingressObjectInfo util.K8sObjectInfo, hostnames []*string, protocols []*string) kongstate.Route {
	_ = "STUB: not implemented"
	// build the route object using the method and pathing information
	return *new(kongstate.Route)
}

// metadata tags aren't added here, they're added by the caller

// attach any hostnames associated with the httproute

// protocolsFromHTTPRoutesGatewayListeners derives Kong route protocols from the Gateway listeners
// referenced by all provided HTTPRoutes' parentRefs.
// It collects unique protocols from all matching listeners.
// It returns nil (relies on Kong Gateway defaults) as a fallback when no matching Gateway listeners are found.
func protocolsFromHTTPRoutesGatewayListeners(storer store.Storer, routes []*gatewayapi.HTTPRoute) []*string {
	_ = "STUB: not implemented"
	return nil
}

// Gateway not found, skip this parentRef.

// Unsupported protocol, skip.

// convertGatewayMatchHeadersToKongRouteMatchHeaders takes an input list of Gateway APIs HTTPHeaderMatch
// and converts these header matching rules to the format expected by go-kong.
func convertGatewayMatchHeadersToKongRouteMatchHeaders(headers []gatewayapi.HTTPHeaderMatch) (map[string][]string, error) {
	_ = "STUB: not implemented"
	// iterate through each provided header match checking for invalid
	// options and otherwise converting to kong type format.
	return nil, nil
}

// getRoutesFromMatches converts all the httpRoute matches to the proper set of kong routes.
func getRoutesFromMatches(
	matches []gatewayapi.HTTPRouteMatch,
	route *kongstate.Route,
	filters []gatewayapi.HTTPRouteFilter,
	tags []*string,
	hasRedirectFilter bool,
	supportRedirectPlugin bool,
) ([]kongstate.Route, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if the rule specifies the redirectFilter, we cannot put all the paths under the same route,
// as the kong plugin needs to know the exact path to use to perform redirection.

// configure path matching information about the route if paths matching was defined
// Kong automatically infers whether or not a path is a regular expression and uses a prefix match by
// default if it is not. For those types, we use the path value as-is and let Kong determine the type.
// For exact matches, we transform the path into a regular expression that terminates after the value

// configure method matching information about the route if method
// matching was defined.

// generate kong plugins from rule.filters

// Configure path matching information about the route if paths matching was defined
// Kong automatically infers whether or not a path is a regular expression and uses a prefix match by
// default if it is not. For those types, we use the path value as-is and let Kong determine the type.
// For exact matches, we transform the path into a regular expression that terminates after the value.

func generateKongRoutePathFromHTTPRouteMatch(match gatewayapi.HTTPRouteMatch) []string {
	_ = "STUB: not implemented"
	return nil
}

// unreachable code

type setKongRoutePluginsOptions struct {
	expressionsRouterEnabled  bool
	redirectKongPluginEnabled bool
}

// setRoutePlugins converts HTTPRouteFilter into Kong plugins. The plugins are set into the given kongstate.Route.
// The plugins can be set in two different ways:
// - Direct conversion from the respective HTTPRouteFilter.
// - ExtensionRef to plugins annotation from the ExtensionRef filter.
func setRoutePlugins(
	route *kongstate.Route,
	filters []gatewayapi.HTTPRouteFilter,
	path string,
	tags []*string,
	options setKongRoutePluginsOptions,
) error {
	_ = "STUB: not implemented"
	return nil
}

// httpRouteFiltersOriginatedPlugins is a set of Kong plugins generated from HTTPRoute filters along with other
// metadata that is required to apply these plugins to a Kong Route.
type httpRouteFiltersOriginatedPlugins struct {
	// Plugins is a list of Kong plugins generated from HTTPRoute filters to be applied to a Kong Route.
	Plugins []kong.Plugin

	// KongRouteModifiers is a list of functions that will be used to modify a Kong Route.
	// These can be used to set additional properties on the Kong Route or changing its properties if required by
	// the filters (e.g. setting different paths).
	KongRouteModifiers []kongRouteModifier

	// PluginsAnnotation is a `konghq.com/plugins: <plugins>` annotation value generated from the ExtensionRef filter.
	PluginsAnnotation string
}

// kongRouteModifier is a function that modifies a Kong route.
type kongRouteModifier func(*kongstate.Route)

// generatePluginsFromHTTPRouteFilters converts HTTPRouteFilter into Kong plugins.
// path is the parameter to be used by the redirect plugin, to perform redirection.
// It returns httpRouteFiltersOriginatedPlugins which contains:
// - generated plugins
// - Kong Route modifiers that need to be applied to the Kong Route
// - PluginsAnnotation that is generated from the ExtensionRef filter.
func generatePluginsFromHTTPRouteFilters(
	filters []gatewayapi.HTTPRouteFilter,
	path string,
	tags []*string,
	options setKongRoutePluginsOptions,
) (httpRouteFiltersOriginatedPlugins, error) {
	_ = "STUB: not implemented"
	return *new(httpRouteFiltersOriginatedPlugins), nil
}

// filters of other types are not supported

// It's possible the above loop generates multiple transformerPlugins of the same type, so we need to merge them.
// It can happen for example when both RequestHeaderModifier and HTTPRouteFilterURLRewrite filters are present.

// This plugin is derived from an HTTPRoute filter, not a KongPlugin, so we apply tags indicating that
// HTTPRoute as the parent Kubernetes resource for these generated transformerPlugins.

// mergePluginsOfTheSameType merges plugins of the same type into a single plugin with merged configurations.
func mergePluginsOfTheSameType(plugins []transformerPlugin) ([]transformerPlugin, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Name is effectively a plugin type.

// If we produced multiple plugins of the same type, we need to merge their configurations now.

// Should never happen as we're passing the same type of objects.

// Sort the plugins by name to ensure that the order is deterministic.

func transformerPluginsToKongPlugins(plugins []transformerPlugin) []kong.Plugin {
	_ = "STUB: not implemented"
	return nil
}

func transformerPluginToKongPlugin(plugin transformerPlugin) kong.Plugin {
	_ = "STUB: not implemented"
	return *new(kong.Plugin)
}

func generateKongRouteModifierFromExtensionRef(pluginNamesFromExtensionRef []string) kongRouteModifier {
	_ = "STUB: not implemented"
	return *new(kongRouteModifier)
}

// hostPortFromHTTPPathModifier returns the part of scheme and hostport in the URL of `Location` header
// for generating configuration of Kong plugins to satisfy `requestRedirect` filter of HTTPRoute.
func schemeHostPortFromHTTPPathModifier(modifier *gatewayapi.HTTPRequestRedirectFilter) (string, string) {
	_ = "STUB: not implemented"
	// Since the `redirect` plugin requires the scheme, we do not change the logic to use `http` scheme when scheme is empty.
	// TODO: According to the spec of gateway API, the original scheme should be kept if no scheme is given.
	// So the logic may be changed if Kong gateway supports:
	// https://github.com/Kong/kubernetes-ingress-controller/issues/6856
	return "", ""
}

// As gateway API specified, if `Port` is nil, port should be left empty for using well-known port for the scheme.
// This changed the behavior in previous versions of using port `80` if the port is not given.

// generateRequestRedirectKongPlugin generates configurations of plugins to satisfy the specification
// of request redirect filter.
func generateRequestRedirectKongPlugin(modifier *gatewayapi.HTTPRequestRedirectFilter, path string) (kong.Plugin, transformerPlugin) {
	_ = "STUB: not implemented"
	return *new(kong.Plugin), *new(transformerPlugin)
}

// only ReplaceFullPath currently supported

// generateRequestRedirectUsingRedirectKongPlugin generates configurations of `redirect` Kong plugin to satisfy the specification
// of request redirect filter.
// Used if Kong version is >= 3.9.
func generateRequestRedirectUsingRedirectKongPlugin(
	modifier *gatewayapi.HTTPRequestRedirectFilter,
) kong.Plugin {
	_ = "STUB: not implemented"
	return *new(kong.Plugin)
}

func generateExtensionRefKongPlugin(modifier *gatewayapi.LocalObjectReference) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// generateRequestHeaderModifierKongPlugin converts a gatewayapi.HTTPRequestHeaderFilter into a
// kong.Plugin of type request-transformer.
func generateRequestHeaderModifierKongPlugin(modifier *gatewayapi.HTTPHeaderFilter) transformerPlugin {
	_ = "STUB: not implemented"
	return *new(transformerPlugin)
}

// generateResponseHeaderModifierKongPlugin converts a gatewayapi.HTTPResponseHeaderFilter into a
// kong.Plugin of type response-transformer.
func generateResponseHeaderModifierKongPlugin(modifier *gatewayapi.HTTPHeaderFilter) transformerPlugin {
	_ = "STUB: not implemented"
	return *new(transformerPlugin)
}

type transformerPluginType string

const (
	transformerPluginTypeRequest  transformerPluginType = "request-transformer"
	transformerPluginTypeResponse transformerPluginType = "response-transformer"
)

// transformerPlugin is a configuration for request-transformer and response-transformer plugins.
type transformerPlugin struct {
	// Type is the type of the transformer plugin (request-transformer or response-transformer).
	Type transformerPluginType `json:"-"`

	Replace TransformerPluginReplaceConfig `json:"replace"`
	Add     TransformerPluginConfig        `json:"add"`
	Append  TransformerPluginConfig        `json:"append"`
	Remove  TransformerPluginConfig        `json:"remove"`
}

// Header represents a header as a string "key:value" or just "key". This is the format accepted
// by TransformerPluginConfig.
type Header string

// NewHeader creates a new Header with the given key and value in format accepted by TransformerPluginConfig.
// For key-only header (e.g. for remove filter), set value to an empty string.
func NewHeader(key, value string) Header {
	_ = "STUB: not implemented"
	// It's important to return the value in the format "key:value" (without a space after the colon)
	// to not have a redundant whitespace (some browser does not trim it).
	return *new(Header)
}

// Having only key is correct in the case of remove filter.

// TransformerPluginConfig is a configuration for request-transformer and response-transformer plugins'
// "add", "append", and "remove" fields.
type TransformerPluginConfig struct {
	Headers []Header `json:"headers,omitempty"`
}

// TransformerPluginReplaceConfig is a configuration for request-transformer and response-transformer plugins'
// "replace" field.
type TransformerPluginReplaceConfig struct {
	Headers []Header `json:"headers,omitempty"`
	URI     string   `json:"uri,omitempty"`
}

func generateHeaderModifierKongPlugin(modifier *gatewayapi.HTTPHeaderFilter, pluginType transformerPluginType) transformerPlugin {
	_ = "STUB: not implemented"
	return *new(transformerPlugin)
}

// modifier.Set is converted to a pair composed of "replace" and "add"

// modifier.Add is converted to "append"

func kongHeaderFormatter(header gatewayapi.HTTPHeader) Header {
	_ = "STUB: not implemented"
	return *new(Header)
}

func generateRequestTransformerForURLRewrite(
	filter *gatewayapi.HTTPURLRewriteFilter,
	path string,
	expressionsRouterEnabled bool,
) ([]transformerPlugin, []kongRouteModifier, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func generateRequestTransformerForURLRewritePath(
	filter *gatewayapi.HTTPURLRewriteFilter,
	path string,
	expressionsRouterEnabled bool,
) (transformerPlugin, kongRouteModifier, error) {
	_ = "STUB: not implemented"
	return *new(transformerPlugin), *new(kongRouteModifier), nil
}

func generateRequestTransformerForURLRewriteHostname(
	filter *gatewayapi.HTTPURLRewriteFilter,
) transformerPlugin {
	_ = "STUB: not implemented"
	return *new(transformerPlugin)
}

// generateRequestTransformerForURLRewriteFullPath generates a request-transformer plugin for the URLRewrite filter
// with a FullPathHTTPPathModifier.
func generateRequestTransformerForURLRewriteFullPath(filter *gatewayapi.HTTPURLRewriteFilter) (transformerPlugin, error) {
	_ = "STUB: not implemented"
	return *new(transformerPlugin), nil
}

// generateRequestTransformerForURLRewritePrefixMatch generates a request-transformer plugin and a route modifier
// for the URLRewrite filter with a PrefixMatchHTTPPathModifier.
func generateRequestTransformerForURLRewritePrefixMatch(
	filter *gatewayapi.HTTPURLRewriteFilter,
	path string,
	expressionsRouterEnabled bool,
) (transformerPlugin, kongRouteModifier) {
	_ = "STUB: not implemented"
	// Normalize the path before passing it down.
	return *new(transformerPlugin), *new(kongRouteModifier)
}

// generateRequestTransformerReplaceURIForURLRewritePrefixMatch generates the replacement URI for the request-transformer
// plugin for the URLRewrite filter with a PrefixMatchHTTPPathModifier.
func generateRequestTransformerReplaceURIForURLRewritePrefixMatch(
	replacePrefixMatch *string,
	path string,
) string {
	_ = "STUB: not implemented"
	return ""
}

// If no ReplacePrefixMatch is provided, we need to use a slash as the replacement URI.

// If the ReplacePrefixMatch is provided, we need to use it as the replacement URI.
// Trim the trailing slash from the ReplacePrefixMatch to avoid double slashes in the final URI.

// In the case of an empty replacePrefixMatch, we need to make sure that the path will always start with a slash,
// even if we have no capture group from the incoming request's URI.

// If path is "/", we need to add a slash before URI captures because the capture group won't include
// the leading slash.

// The below is a Lua ternary operator that checks if the captured group is nil, and if so, replaces it with
// a slash. Otherwise, it appends the captured group to a slash.

// Otherwise, we do not need to add a leading slash before URI captures.
// The below is a Lua ternary operator that checks if the captured group is nil, and if so, replaces it with
// a slash. Otherwise, it returns the captured group (in this case the captured group will always have a
// leading slash).

// Otherwise, we concatenate the replacement URI with the captured group.
// If path is "/", we need to add a slash before URI captures because the capture group won't include the
// leading slash.

// The below Lua ternary operator checks if the captured group is nil, and if so, replaces it with
// an empty string (as we already know replacePrefixMatch is not empty so the resulting path will always have
// a leading slash). Otherwise, it appends the captured group to a slash (as the captured group won't
// have the leading slash).

// Simply concatenate the replacement URI with the captured group as the captured group will always have a
// leading slash.

// generateKongRouteModifierForURLRewritePrefixMatch generates a Kong route modifier for the URLRewrite filter with a
// PrefixMatchHTTPPathModifier.
// One of the paths will match the exact path, and the other will match subpaths with a capture group.
// The capture group can be used in the request-transformer plugin to replace the path.
// Please note that depending on the path, the capture group will:
// - Exclude the leading slash if the path is root.
// - Include the leading slash otherwise.
func generateKongRouteModifierForURLRewritePrefixMatch(path string, expressionsRouterEnabled bool) func(route *kongstate.Route) {
	_ = "STUB: not implemented"
	return nil
}

// If expressions router is enabled, we do not set the route because we have set it in generating the route from its matches.

// Otherwise, we set the Kong Route's paths.

// The first path matches the exact path.

// The second path matches subpaths, including a single slash.

// If the path is "/", we don't capture the slash as Kong Route's path has to begin with a slash.
// If we captured the slash, we'd generate "(/.*)", and it'd be rejected by Kong.

// If the path is not "/", i.e. it has a prefix, we capture the slash to make it possible to
// route "/prefix" to "/replacement" and "/prefix/" to "/replacement/" correctly.

// normalizePath normalizes the path by making it:
// - a slash if it's empty or "/",
// - a path without trailing slash otherwise.
func normalizePath(path string) string { _ = "STUB: not implemented"; return "" }

func isPathRoot(path string) bool { _ = "STUB: not implemented"; return false }
