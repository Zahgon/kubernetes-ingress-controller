package subtranslator

import (
	"github.com/go-logr/logr"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator/atc"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

func generateMatcherFromHTTPRouteMatch(match gatewayapi.HTTPRouteMatch, containReplacePrefixMatchURLRewriteFilter bool) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

func appendRegexBeginIfNotExist(regex string) string { _ = "STUB: not implemented"; return "" }

func pathMatcherFromHTTPPathMatch(pathMatch *gatewayapi.HTTPPathMatch, containReplacePrefixMatchURLRewriteFilter bool) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// if path ends with /, we should remove the trailing / because it should be ignored.
// So we normalize the path when the path match type is prefix.
// https://gateway-api.sigs.k8s.io/references/spec/#gateway.networking.k8s.io/v1.PathMatchType

// When the path match type is `prefix` and the rule contains a URLRewrite filtre with `ReplacePrefixMatch`, we generate two predicates:
// One of the paths will match the exact path, and the other will match subpaths with a capture group.
// The capture group can be used in the request-transformer plugin to replace the path.
// Please note that depending on the path, the capture group will:
// - Exclude the leading slash if the path is root.
// - Include the leading slash otherwise.

// If the path is "/", we don't capture the slash as Kong Route's path has to begin with a slash.
// If we captured the slash, we'd generate "(/.*)", and it'd be rejected by Kong.

// If the path is not "/", i.e. it has a prefix, we capture the slash to make it possible to
// route "/prefix" to "/replacement" and "/prefix/" to "/replacement/" correctly.

// Otherwise, we generate an "Or" expression of an exact match and a prefix match, like
// path == "/prefix" || path ^= "/prefix/".

// should be unreachable

func headerMatcherFromHTTPHeaderMatch(headerMatch gatewayapi.HTTPHeaderMatch) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// should be unreachable

func headerMatcherFromHTTPHeaderMatches(headerMatches []gatewayapi.HTTPHeaderMatch) atc.Matcher {
	_ = "STUB: not implemented"
	// sort headerMatches by names to generate a stable output.
	return *new(atc.Matcher)
}

func queryParamMatcherFromHTTPQueryParamMatch(queryParamMatch gatewayapi.HTTPQueryParamMatch) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// should be unreachable

func queryParamMatcherFromHTTPQueryParamMatches(queryParamMatches []gatewayapi.HTTPQueryParamMatch) atc.Matcher {
	_ = "STUB: not implemented"
	// Sort queryParamMatches by names to generate a stable output.
	return *new(atc.Matcher)
}

func matchersFromParentHTTPRoute(hostnames []string, metaAnnotations map[string]string) []atc.Matcher {
	_ = "STUB: not implemented"
	// translate hostnames.
	return nil
}

// translate SNIs.

type SplitHTTPRouteMatch struct {
	Source   *gatewayapi.HTTPRoute
	Hostname string
	Match    gatewayapi.HTTPRouteMatch
	// OptionalNamedRouteRule represents RouteName - an optional name
	// of the particular route that can be defined in the K8s HTTPRoute,
	// https://gateway-api.sigs.k8s.io/geps/gep-995/#api.
	OptionalNamedRouteRule string
	RuleIndex              int
	MatchIndex             int
}

// SplitHTTPRoute splits HTTPRoutes into matches with at most one hostname, and one rule
// with exactly one match. It will split one rule with multiple hostnames and multiple matches
// to one hostname and one match per each HTTPRoute.
func SplitHTTPRoute(httproute *gatewayapi.HTTPRoute) []SplitHTTPRouteMatch {
	_ = "STUB: not implemented"
	return nil
}

// HTTPRoute has no hostnames. Split by rule and match, with an empty hostname.

// HTTPRoute has at least one hostname, split by hostname first.

type SplitHTTPRouteMatchToKongRoutePriority struct {
	Match    SplitHTTPRouteMatch
	Priority RoutePriorityType
}

type HTTPRoutePriorityTraits struct {
	PreciseHostname bool
	HostnameLength  int
	PathType        gatewayapi.PathMatchType
	PathLength      int
	HeaderCount     int
	HasMethodMatch  bool
	QueryParamCount int
}

// calculateHTTPRouteMatchPriorityTraits calculates the parts of priority
// that can be decided by the fields in spec of the match split from HTTPRoute.
// Specification of priority goes as follow:
// (The following comments are extracted from gateway API specification about HTTPRoute)
//
// In the event that multiple HTTPRoutes specify intersecting hostnames,
// precedence must be given to rules from the HTTPRoute with the largest number of:
//
//   - Characters in a matching non-wildcard hostname.
//   - Characters in a matching hostname.
//
// If ties exist across multiple Routes, the matching precedence rules for HTTPRouteMatches takes over.
//
// Proxy or Load Balancer routing configuration generated from HTTPRoutes MUST prioritize matches based on the following criteria, continuing on ties.
// Across all rules specified on applicable Routes, precedence must be given to the match having:
//
//   - "Exact” path match.
//   - "Prefix" path match with largest number of characters.
//   - Method match.
//   - Largest number of header matches.
//   - Largest number of query param matches.
func calculateHTTPRouteMatchPriorityTraits(match SplitHTTPRouteMatch) HTTPRoutePriorityTraits {
	_ = "STUB: not implemented"
	return *new(HTTPRoutePriorityTraits)
}

// fill traits from hostname.

// if the hostname does not start with *, the split HTTPRoute should have precise hostname.

// fill traits from path match.

// fill path type.

// fill path length.

// fill method match.

// fill number of header matches.

// fill number of query parameters.

// EncodeToPriority turns HTTPRoute priority traits into the integer expressed priority.
//
//		   4                   3                   2                   1
//	 3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0
//	+-+---------------+-+-+-------------------+-+---------+---------+-----------------------+
//	|P| host len      |E|R|  Path length      |M|Header No|Query No.| relative order        |
//	+-+---------------+-+-+-------------------+-+---------+-------- +-----------------------+
//
// Where:
// P: set to 1 if the hostname is non-wildcard.
// host len: host length of hostname.
// E: set to 1 if the path type is `Exact`.
// R: set to 1 if the path type in `RegularExpression`.
// Path length: length of `path.Value`.
// M: set to 1 if Method match is specified.
// Header No.: number of header matches.
// Query No.: number of query parameter matches.
// relative order: relative order of creation timestamp, namespace and name and internal rule/match order between different (split) HTTPRoutes.
func (t HTTPRoutePriorityTraits) EncodeToPriority() RoutePriorityType {
	_ = "STUB: not implemented"

	// PreciseHostnameShiftBits assigns bit 43 for marking if the hostname is non-wildcard.
	return *new(RoutePriorityType)
}

// HostnameLengthShiftBits assigns bits 35-42 for the length of hostname.

// ExactPathShiftBits assigns bit 34 to mark if the match is exact path match.

// RegularExpressionPathShiftBits assigns bit 33 to mark if the match is regex path match.

// PathLengthShiftBits assigns bits 23-32 to path length. (max length = 1024, but must start with /)

// MethodMatchShiftBits assigns bit 22 to mark if method is specified.

// HeaderNumberShiftBits assign bits 17-21 to number of headers. (max number of headers = 16)

// QueryParamNumberShiftBits makes bits 12-16 used for number of query params (max number of query params = 16)

// bits 0-11 are used for relative order of creation timestamp, namespace/name, and internal order of rules and matches.
// the bits are calculated by sorting HTTPRoutes with the same priority calculated from the fields above
// and start from all 1s, then decrease by one for each HTTPRoute.

// max length of path is 1024, but path must start with /, so we use PathLength-1 to fill the bits.

// assignRoutePriorityToSplitHTTPRouteMatches assigns priority to
// ALL split matches from ALL HTTPRoutes in the cache.
// Firstly assign "fixed" bits by the following fields of the match:
// hostname, path type, path length, method match, number of header matches, number of query param matches.
// If ties exists in the first step, where multiple matches has the same priority
// calculated from the fields, we run a sort for the matches in the tie
// and assign the bits for "relative order" according to the sorting result of these matches.
func assignRoutePriorityToSplitHTTPRouteMatches(
	logger logr.Logger,
	splitHTTPRouteMatches []SplitHTTPRouteMatch,
) []SplitHTTPRouteMatchToKongRoutePriority {
	_ = "STUB: not implemented"
	return nil
}

// Bits 0-11 (12 bits) are assigned for relative order of matches.
// If multiple matches are assigned to the same priority in the previous step,
// sort them then starts with 2^12 -1 and decrease by one for each HTTPRoute;
// If only one match occupies the priority, fill the relative order bits with all 1s.

// Although it is very unlikely that there are 2^12 = 4096 HTTPRoutes
// should be given priority by their relative order, here we limit the
// relativeOrderBits to be at least 0.

// Just in case, log a very unlikely scenario where we have more than 2^12 matches with the same base
// priority and we have no bit space for them to be deterministically ordered.

func compareSplitHTTPRouteMatchesRelativePriority(match1, match2 SplitHTTPRouteMatch) bool {
	_ = "STUB: not implemented"
	return false
}

// compare by creation timestamp.

// compare by namespace.

// compare by name.

// if ties still exist, compare by internal rule order and match order.

// should be unreachable.

// kongExpressionRouteFromHTTPRouteMatchWithPriority translates a split HTTPRoute match into expression
// based kong route with assigned priority.
func kongExpressionRouteFromHTTPRouteMatchWithPriority(
	httpRouteMatchWithPriority SplitHTTPRouteMatchToKongRoutePriority,
	options TranslateHTTPRouteRulesToKongRouteOptions,
) (*kongstate.Route, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Since we split HTTPRoutes by hostname, rule and match, we generate the route name in
// httproute.<namespace>.<name>.<hostname>.<rule index>.<match index> format.

// If the rule contains a URLRewrite filter with `ReplacePrefixMatch` modifier,
// we should translate the prefix path match to a regex match to create a capture group to make sure that path is correctly modified.
// For example, to replace `/prefix/*` to `/replace/*`, we should capture the part after `/prefix/` into group $1 and modify the path to `/replace/$1`.

// stripPath needs to be disabled by default to be conformant with the Gateway API

// generate ATC matcher from hostname in the match and annotations of parent HTTPRoute.

// generate ATC matcher from split HTTPRouteMatch itself.

// generate a "catch-all" route if the generated expression is empty.

// translate filters in the rule.

// since we have one match to translate, we do not need to generate request redirect for each match.

// groupHTTPRouteMatchesWithPrioritiesByRule groups split HTTPRoute matches that has priorities assigned by the source HTTPRoute rule,.
func groupHTTPRouteMatchesWithPrioritiesByRule(
	logger logr.Logger, routes []*gatewayapi.HTTPRoute,
) splitHTTPRouteMatchesWithPrioritiesGroupedByRule {
	_ = "STUB: not implemented"
	return *new(splitHTTPRouteMatchesWithPrioritiesGroupedByRule)
}

// assign priorities to split HTTPRoutes.

// group the matches with priorities by its source HTTPRoute rule.

// translateSplitHTTPRouteMatchesToKongstateRoutesWithExpression translates a list of split HTTPRoute matches with assigned priorities
// that are pointing to the same service to list of kongstate route with expressions.
func translateSplitHTTPRouteMatchesToKongstateRoutesWithExpression(
	matchesWithPriorities []SplitHTTPRouteMatchToKongRoutePriority,
	options TranslateHTTPRouteRulesToKongRouteOptions,
) ([]kongstate.Route, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Since each match is assigned a deterministic priority, we have to generate one route for each split match
// because every match have a different priority.
// TODO: update the algorithm to assign priorities to matches to make it possible to consolidate some matches.
// For example, we can assign the same priority to multiple matches from the same rule if they tie on the priority from the fixed fields:
// https://github.com/Kong/kubernetes-ingress-controller/issues/6807
