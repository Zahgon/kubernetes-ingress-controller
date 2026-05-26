package subtranslator

import (
	"regexp"

	netv1 "k8s.io/api/networking/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator/atc"
)

var (
	headerAnnotationRegexPrefix = "~*"

	validMethods = regexp.MustCompile(`\A[A-Z]+$`)

	// hostnames are complicated. shamelessly cribbed from https://stackoverflow.com/a/18494710
	// TODO if the Kong core adds support for wildcard SNI route match criteria, this should change.
	validSNIs  = regexp.MustCompile(`^([a-zA-Z0-9]+(-[a-zA-Z0-9]+)*)+(\.([a-zA-Z0-9]+(-[a-zA-Z0-9]+)*))*$`)
	validHosts = regexp.MustCompile(`^(\*\.)?([a-zA-Z0-9]+(-[a-zA-Z0-9]+)*)+(\.([a-zA-Z0-9]+(-[a-zA-Z0-9]+)*))*?(\.\*)?$`)
)

const IngressDefaultBackendPriority RoutePriorityType = 0

func (m *ingressTranslationMeta) translateIntoKongExpressionRoute() *kongstate.Route {
	_ = "STUB: not implemented"
	// '_' is not allowed in a host, so use '_' to replace a possible occurrence of  '*' since '*' is not allowed in Kong.
	return nil
}

// translate hosts.

// translate paths.

// translate headers.

// translate methods.

// translate SNIs.

// pathMatcherFromIngressPath translate ingress path into matcher to match the path.
func pathMatcherFromIngressPath(httpIngressPath netv1.HTTPIngressPath, regexPathPrefix string) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// Prefix paths.

// empty string in prefix path matches prefix "/".

// otherwise, match /<path>/* or /<path>.

// Exact paths.

// Implementation Specific match. treat it as regex match if it begins with a regex prefix (/~ by default),
// otherwise generate a prefix match.

// empty path. matches prefix "/" to match any path.

// regex match.

// regex match matches a prefix of the whole path, so we need to add a line start annotation in the regex.

// headerMatcherFromHeaders generates matcher to match headers in HTTP requests.
func headerMatcherFromHeaders(headers map[string][]string) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// To make a stable result from the same annotations, sort the header names first.

// extract values.

// transfer header name to lowercase and replace "-" with "_", which is used in expressions of kong routes.

// header "Host" should be skipped, they are processed in "http.host".

// values for the same headers ar "or"ed to match any of the values.

// generate a predicate using regex match if value starts with the special prefix "~*".

// otherwise, genereate a predicate using exact match.

// matchers from different headers are "and"ed to match al rules to match headers.

// methodMatcherFromMethods generates matcher to match http methods.
func methodMatcherFromMethods(methods []string) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

// sniMatcherFromSNIs generates matchers to match TLS SNIs.
func sniMatcherFromSNIs(snis []string) atc.Matcher {
	_ = "STUB: not implemented"
	return *new(atc.Matcher)
}

type IngressRoutePriorityTraits struct {
	MatchFields   int
	PlainHostOnly bool
	HeaderCount   int
	MaxPathLength int
	HasRegexPath  bool
}

// EncodeToPriority encodes the traits to `priority` field used in Kong expression based routes.
// The bits are assigned in the following way:
//
//	      4                   3                   2                   1
//	3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0 9 8 7 6 5 4 3 2 1 0
//
// +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
// | MF  | Header Number |P|         PRESERVED           |R|          Path Length          |
// +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
//
// Where:
//   - MF (Match Fields): how many fields there are to match on (path, host, headers, methods, SNIs).
//   - Header Number: number of headers to match.
//   - PRESERVED: reserved for future use if we want add other fields into consideration.
//   - P (Plain Host): set if ALL hosts are non-wildcard.
//   - R (Regex): if set, regex match is used.
//   - Path Length: maximum length of the path to match.
func (t IngressRoutePriorityTraits) EncodeToPriority() RoutePriorityType {
	_ = "STUB: not implemented"
	// route.priority in admin API could only use the lowest 52 bits
	// because the numbers in JSON are parsed into double precision floating numbers.
	return *new(RoutePriorityType)
}

// lowest 16 bits (0~15) are used for max path length.

// regexPathShiftBits uses the 16th bit for marking if regex match on path exists.

// bits 17~31 are preserved.

// plainHostShiftBits uses the 32nd bit for marking if ALL hosts are non-wildcard.

// headerNumberShiftBits makes bits 33~40 used for number of headers.

// matchFieldsShiftBits uses bits 41 and over (41~43 since there are at most 5 fields).

// add max path length.

// add regex path mark.

// add plain host mark.

// calculateIngressRoutePriorityTraits calculate the attributes to decide the priority
// of the Kong expression based route generated from ingress.
func calculateIngressRoutePriorityTraits(
	paths []netv1.HTTPIngressPath,
	regexPathPrefix string,
	ingressHost string,
	ingressAnnotations map[string]string,
) IngressRoutePriorityTraits {
	_ = "STUB: not implemented"
	return *new(IngressRoutePriorityTraits)
}

// add 1 to matchFields if path is non-empty.

// since we will generate regex path for exact and prefix matches in traditional routes,
// we should consider them as using regex path.

// trim all leading '/'s and calculate the length by '/'+ trimmed path.
// for example: len("/foo") = 4; len("/foo/") = 5; len("//foo") = 4.

// trim all leading and trailing '/' s and calculate the length by '/' + trimmed path + '/' (except that len("/")=1)
// for example: len("/foo") = 5; len("/foo/") = 5; len("//foo/bar") = len("/foo/bar//") = 9.

// regex path match, calculate the length by length of regex part.

// non-regex path.

// find out all hosts from ingressHosts and annotations.

// if the route have at least one host match, match field number is increased.

// look through all hosts to see if they are all non-wildcard hosts.

// extract headers from annotations to calculate header count.

// add match fields by 1 if methods, snis exists in annotations.

// calculateExpressionRoutePriority calculates the priority of the generated route.
// It basically follows the calculating method used in Kong's traditional compatible router.
//   - First, sort by number of fields specified (methods, hosts, headers, paths, snis)
//   - Then, if both routes have hosts, the routes having only plain(non-wildcard) hosts has
//     higher priority than routes having at least one wildcard host
//   - Then, sort by numer of different headers (maximum header count = 255).
//   - Then, paths with regex match has higher priority than prefix match.
//   - Then, sort by regex_priority field (not supported in KIC with expression routes).
//   - At last, sort by maximum length of paths in the route.
func calculateExpressionRoutePriority(
	paths []netv1.HTTPIngressPath,
	regexPathPrefix string,
	ingressHost string,
	ingressAnnotations map[string]string,
) RoutePriorityType {
	_ = "STUB: not implemented"
	return *new(RoutePriorityType)
}
