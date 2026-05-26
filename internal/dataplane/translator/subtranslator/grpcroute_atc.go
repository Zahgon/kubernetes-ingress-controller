package subtranslator

import (
	"github.com/go-logr/logr"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator/atc"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

func generateMatcherFromGRPCMatch(match gatewayapi.GRPCRouteMatch, hostnames []string, metaAnnotations map[string]string) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// methodMatcherFromGRPCMethodMatch translates ONE GRPC method match in GRPCRoute to ATC matcher.
func methodMatcherFromGRPCMethodMatch(methodMatch *gatewayapi.GRPCMethodMatch) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// should be unreachable

// methodMatcherFromGRPCExactMethodMatch translates exact GRPC method match to ATC matcher.
// reference: https://gateway-api.sigs.k8s.io/geps/gep-1016/?h=#method-matchers
func methodMatcherFromGRPCExactMethodMatch(service *string, method *string) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// should not happen, but we gernerate a catch-all matcher here.

// Prefix /${SERVICE}/

// Suffix /${METHOD}

// service and method are both specified

// methodMatcherFromGRPCRegexMethodMatch translates regular expression GRPC method match to ATC matcher.
// reference: https://gateway-api.sigs.k8s.io/geps/gep-1016/?h=#type-regularexpression
func methodMatcherFromGRPCRegexMethodMatch(service *string, method *string) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// the regex to match service part and method part match any non-empty string if they are not specified.

func headerMatcherFromGRPCHeaderMatches(headerMatches []gatewayapi.GRPCHeaderMatch) atc.Matcher {
	_ = "STUB: not implemented"
	// Sort headerMatches by names to generate a stable output.
	return *new(atc.Matcher)
}

// For GRPC and HTTP code is common,
// due too limitations of generics in Go converting seems to be the best option.

// SplitGRPCRoute splits a GRPCRoute by hostname and match into multiple matches.
// Each split match contains at most 1 hostname, and 1 rule with 1 match.
func SplitGRPCRoute(grpcroute *gatewayapi.GRPCRoute) []SplitGRPCRouteMatch {
	_ = "STUB: not implemented"
	return nil
}

// split out a match with only the hostname (non-empty only) when there are no matches in rule.

// empty grpcRoute match with ALL nil fields

// split GRPCRoute by matches if no hostname specified in spec.

// split by hostname, then split further by rule and match.

type GRPCRoutePriorityTraits struct {
	// PreciseHostname is set to true if the hostname is non-wildcard.
	PreciseHostname bool
	// HostnameLength is the length of hostname. Max 253.
	HostnameLength int
	// MethodMatchType is the type of method match (if exists).
	// preserve this field since the API specification has not provided priority of type of method match yet.
	// (In normal situation should be higher than length of service/method value).
	// related issue: https://github.com/kubernetes-sigs/gateway-api/issues/2216
	MethodMatchType gatewayapi.GRPCMethodMatchType
	// ServiceLength is the length of GRPC service name. Max 1024.
	ServiceLength int
	// MethodLength is the length of GRPC method name. Max 1024.
	MethodLength int
	// HeaderCount is the number of header matches in the match. Max 16.
	HeaderCount int
}

// CalculateGRCPRouteMatchPriorityTraits calculates the traits to decide
// priority based on the hostname and match split from source GRPCRoute.
// Specification of priority goes as follow:
// (The following comments are extracted from gateway API specification about GRPCRoute)
//
// Precedence MUST be given to the rule with the largest number of:
//   - Characters in a matching non-wildcard hostname.
//   - Characters in a matching hostname.
//   - Characters in a matching service.
//   - Characters in a matching method.
//   - Header matches.
//
// Method match type is preserved since the specification of GRPCRoute has not provided its priority yet.
func CalculateGRCPRouteMatchPriorityTraits(match SplitGRPCRouteMatch) GRPCRoutePriorityTraits {
	_ = "STUB: not implemented"
	return *new(GRPCRoutePriorityTraits)
}

// calculate traits from hostname.

// calculate traits from match.

// extract header count.

// EncodeToPriority turns GRPCRoute priority traits into the integer expressed priority.
//
//		   4                   3                   2                   1
//	 3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0
//	+-+---------------+---------------------+---------------------+---------+----------------+
//	|P| host len      | GRPC service length | GRPC method length  |Header No| relative order |
//	+-+---------------+---------------------+---------------------+---------+----------------+
//
// Where:
// P: set to 1 if the hostname is non-wildcard.
// host len: length of hostname.
// GRPC service length: length of `Service` part in method match
// GRPC method length: length of `Method` part in method match
// Header No.: number of header matches.
// relative order: relative order of creation timestamp, namespace and name and internal rule/match order between different (split) GRPCRoutes.
//
// REVIEW: althogh not specified in official docs, do we need to assign a bit for GRPC method match type
// to assign higher priority for method match with `Exact` match?
func (t GRPCRoutePriorityTraits) EncodeToPriority() RoutePriorityType {
	_ = "STUB: not implemented"

	// PreciseHostnameShiftBits assigns bit 43 for marking if the hostname is non-wildcard.
	return *new(RoutePriorityType)
}

// HostnameLengthShiftBits assigns bits 35-42 for the length of hostname.

// ServiceLengthShiftBits assigns bits 24-34 for the length of `Service` in method match.

// MethodLengthShiftBits assigns bits 13-23 for the length of `Method` in method match.

// HeaderCountShiftBits assigns bits 8-12 for the number of header matches.

// bits 0-7 are used for relative order of creation timestamp, namespace/name, and internal order of rules and matches.
// the bits are calculated by sorting GRPCRoutes with the same priority calculated from the fields above
// and start from all 1s, then decrease by one for each GRPCRoute.

// SplitGRPCRouteMatch is the GRPCRouteMatch split by rule and match from the source GRPCRoute.
// RuleIndex and MatchIndex annotates the place of the match in the source GRPCRoute.
type SplitGRPCRouteMatch struct {
	Source     *gatewayapi.GRPCRoute
	Hostname   string
	Match      gatewayapi.GRPCRouteMatch
	RuleIndex  int
	MatchIndex int
}

type SplitGRPCRouteMatchToPriority struct {
	Match    SplitGRPCRouteMatch
	Priority uint64
}

// AssignRoutePriorityToSplitGRPCRouteMatches assigns priority to ALL split GRPCRoute matches
// that are split by hostnames and matches from GRPCRoutes listed from the cache.
// Firstly assign "fixed" bits by the following fields of the matches:
// hostname, GRPC method match, number of header matches.
// If ties exists in the first step, where multiple matches has the same priority
// calculated from the fields, we run a sort for the matches in the tie
// and assign the bits for "relative order" according to the sorting result of these matches.
func AssignRoutePriorityToSplitGRPCRouteMatches(
	logger logr.Logger,
	splitGRPCouteMatches []SplitGRPCRouteMatch,
) []SplitGRPCRouteMatchToPriority {
	_ = "STUB: not implemented"
	return nil
}

// Bits 0-7 (8 bits) are assigned for relative order of GRPCRoutes.
// If multiple GRPCRoutes are assigned to the same priority in the previous step,
// sort them then starts with 2^8 -1 and decrease by one for each GRPCRoute;
// If only one GRPCRoute occupies the priority, fill the relative order bits with all 1s.

// Although it is very unlikely that there are 2^8 = 256 GRPCRoutes
// should be given priority by their relative order, here we limit the
// relativeOrderBits to be at least 0.

// Just in case, log a very unlikely scenario where we have more than 2^8 routes with the same base
// priority and we have no bit space for them to be deterministically ordered.

// compareSplitGRPCRouteMatchesRelativePriority compares the "relative order" of two matches split from GRPCRoutes.
// When it returns true, match1 will take precedence over match2 if priority came from host and match ties.
// The order should be decided by: (extracted from API specification in gateway API documents):
//
// If ties still exist across multiple Routes, matching precedence MUST be determined in order of the following criteria, continuing on ties:
// - The oldest Route based on creation timestamp.
// - The Route appearing first in alphabetical order by “{namespace}/{name}”.
// If ties still exist within the Route that has been given precedence,
// matching precedence MUST be granted to the first matching rule meeting the above criteria.
func compareSplitGRPCRouteMatchesRelativePriority(match1, match2 SplitGRPCRouteMatch) bool {
	_ = "STUB: not implemented"
	return false
}

// compare by creation timestamp.

// compare by namespace.

// compare by name.

// if ties still exist, compare by internal rule order and match order.

// should be unreachable.

// KongExpressionRouteFromSplitGRPCRouteMatchWithPriority generates expression based
// Kong route from split GRPCRoute match which contains one or no hostname, and a GRPCRoute match,
// with its priority is beforehand.
func KongExpressionRouteFromSplitGRPCRouteMatchWithPriority(
	matchWithPriority SplitGRPCRouteMatchToPriority,
) kongstate.Route {
	_ = "STUB: not implemented"
	return *new(kongstate.Route)
}

// since we split GRPCRoute by hostname, rule and match, we generate the route name in
// grpcroute.<namespace>.<name>.<hostname>.<rule index>.<match index> format.

// KongServiceNameFromSplitGRPCRouteMatch generates the name of translated Kong service
// from split GRPCRoute match with the source GRPCRoute and rule index.
func KongServiceNameFromSplitGRPCRouteMatch(match SplitGRPCRouteMatch) string {
	_ = "STUB: not implemented"
	// fill hostname.
	return ""
}

// pattern grpcroute.<namespace>.<name>.<hostname>.<rule index>.
