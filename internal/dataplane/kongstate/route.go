package kongstate

import (
	"regexp"

	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/util"
)

// Route represents a Kong Route and holds a reference to the Ingress
// rule.
type Route struct {
	kong.Route

	Ingress          util.K8sObjectInfo
	Plugins          []kong.Plugin
	ExpressionRoutes bool
}

var (
	validMethods      = regexp.MustCompile(`\A[A-Z]+$`)
	validPathHandling = regexp.MustCompile(`v\d`)

	// hostnames are complicated. shamelessly cribbed from https://stackoverflow.com/a/18494710
	// TODO if the Kong core adds support for wildcard SNI route match criteria, this should change.
	validSNIs  = regexp.MustCompile(`^([a-zA-Z0-9]+(-[a-zA-Z0-9]+)*)+(\.([a-zA-Z0-9]+(-[a-zA-Z0-9]+)*))*$`)
	validHosts = regexp.MustCompile(`^(\*\.)?([a-zA-Z0-9]+(-[a-zA-Z0-9]+)*)+(\.([a-zA-Z0-9]+(-[a-zA-Z0-9]+)*))*?(\.\*)?$`)
)

// normalizeProtocols prevents users from mismatching grpc/http.
func (r *Route) normalizeProtocols() {
	_ = "STUB: not implemented"
	// skip updating protocols if expression routes enabled.
	return
}

// grpc(s) doesn't accept strip_path

// useSSLProtocol updates the protocol of the route to either https or grpcs, or https and grpcs.
func (r *Route) useSSLProtocol() { _ = "STUB: not implemented"; return }

func (r *Route) overrideStripPath(anns map[string]string) { _ = "STUB: not implemented"; return }

func (r *Route) overrideProtocols(anns map[string]string) { _ = "STUB: not implemented"; return }

//nolint:prealloc

func (r *Route) overrideHTTPSRedirectCode(anns map[string]string) {
	_ = "STUB: not implemented"
	return
}

func (r *Route) overridePreserveHost(anns map[string]string) { _ = "STUB: not implemented"; return }

func (r *Route) overrideRegexPriority(anns map[string]string) { _ = "STUB: not implemented"; return }

func (r *Route) overrideMethods(logger logr.Logger, anns map[string]string) {
	_ = "STUB: not implemented"
	return
}

// if any method is invalid (not an uppercase alpha string),
// discard everything

func (r *Route) overrideSNIs(logger logr.Logger, anns map[string]string) {
	_ = "STUB: not implemented"
	return
}

// this is not a length check because we specifically want to provide a means
// to set "no SNI criteria", by providing the annotation with an empty string value

// SNI is not a valid hostname

// overrideByAnnotation sets Route protocols via annotation.
func (r *Route) overrideByAnnotation(logger logr.Logger) { _ = "STUB: not implemented"; return }

// skip the fields that are not supported when kong is using expression router:
// `regexPriority`, `methods`, `snis`, `hosts`, `headers`, `pathHandling`,

// Override sets Route fields by KongIngress first, then by annotation.
func (r *Route) Override(logger logr.Logger) { _ = "STUB: not implemented"; return }

// overrideRequestBuffering ensures defaults for the request_buffering option.
func (r *Route) overrideRequestBuffering(logger logr.Logger, anns map[string]string) {
	_ = "STUB: not implemented"
	return
}

// the annotation is not set, quit

// the value provided is not a parseable boolean, quit

// overrideResponseBuffering ensures defaults for the response_buffering option.
func (r *Route) overrideResponseBuffering(logger logr.Logger, anns map[string]string) {
	_ = "STUB: not implemented"
	return
}

// the annotation is not set, quit

// the value provided is not a parseable boolean, quit

// overrideHosts appends Host-Aliases to Hosts.
func (r *Route) overrideHosts(logger logr.Logger, anns map[string]string) {
	_ = "STUB: not implemented"
	return
}

// the annotation is not set, quit

// avoid allowing duplicate hosts or host-aliases from being added

// Merge hosts and host-aliases

// Host Alias is not a valid hostname

func (r *Route) overrideHeaders(anns map[string]string) { _ = "STUB: not implemented"; return }

func (r *Route) overridePathHandling(logger logr.Logger, anns map[string]string) {
	_ = "STUB: not implemented"
	return
}
