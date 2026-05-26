package subtranslator

import (
	"regexp"

	corev1 "k8s.io/api/core/v1"
	netv1 "k8s.io/api/networking/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configurationv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1alpha1"
	incubatorv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/incubator/v1alpha1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// -----------------------------------------------------------------------------
// Ingress Translation - Public Functions
// -----------------------------------------------------------------------------

// TranslatedKubernetesObjectsCollector is an interface for collecting Kubernetes objects that have been translated
// successfully.
type TranslatedKubernetesObjectsCollector interface {
	Add(client.Object)
}

// FailuresCollector is an interface for collecting failures during translation.
type FailuresCollector interface {
	PushResourceFailure(reason string, causingObjects ...client.Object)
}

type TranslateIngressFeatureFlags struct {
	// ExpressionRoutes indicates whether to translate Kubernetes objects to expression based Kong Routes.
	ExpressionRoutes bool

	// KongServiceFacade indicates whether we should support KongServiceFacade as Ingress backends.
	KongServiceFacade bool
}

// TranslateIngresses receives a slice of Kubernetes Ingress objects and produces a translated set of kong.Services
// and kong.Routes which will come wrapped in a kongstate.Service object.
func TranslateIngresses(
	ingresses []*netv1.Ingress,
	icp configurationv1alpha1.IngressClassParametersSpec,
	flags TranslateIngressFeatureFlags,
	translatedObjectsCollector TranslatedKubernetesObjectsCollector,
	failuresCollector FailuresCollector,
	storer store.Storer,
) map[string]kongstate.Service {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// Ingress Translation - Private Consts & Vars
// -----------------------------------------------------------------------------

var defaultHTTPIngressPathType = netv1.PathTypeImplementationSpecific

const (
	defaultHTTPPort = 80
	defaultRetries  = 5
)

func ingressRouteProtocols(a map[string]string) []*string { _ = "STUB: not implemented"; return nil }

// defaultServiceTimeoutKongFormat returns the defaultServiceTimeout in format
// expected by Kong (pointer to an integer representing milliseconds).
//
// defaultServiceTimeout indicates the amount of time by default that we wait
// for connections to an underlying Kubernetes service to complete in the
// data-plane. The current value is based on a historical default that started
// in version 0 of the ingress controller.
func defaultServiceTimeoutInKongFormat() *int { _ = "STUB: not implemented"; return nil }

// -----------------------------------------------------------------------------
// Ingress Translation - Private - Index
// -----------------------------------------------------------------------------

// ingressTranslationIndex is a de-duplicating index of the contents of a
// Kubernetes Ingress resource, where the key is a combination of data from
// that resource which makes it unique for the purpose of translating it into
// kong.Services and kong.Routes and the value is a combination of various
// metadata needed to configure and name those kong.Services and kong.Routes
// plus the URL paths which make those routes actionable. This index is used
// to enable compiling a minimal set of kong.Routes when translating into
// Kong resources for each rule in the ingress spec, where the combination of:
//
// - ingress.Namespace
// - ingress.Name
// - host for the Ingress rule
// - Kubernetes Service for the Ingress rule
// - the port for the Kubernetes Service
//
// are unique. For ingress spec rules which are not unique along those
// data-points, a separate kong.Service and separate kong.Routes will be created
// for each unique combination.
type ingressTranslationIndex struct {
	cache             map[string]*ingressTranslationMeta
	featureFlags      TranslateIngressFeatureFlags
	failuresCollector FailuresCollector
	storer            store.Storer
}

func newIngressTranslationIndex(flags TranslateIngressFeatureFlags, failuresCollector FailuresCollector, storer store.Storer) *ingressTranslationIndex {
	_ = "STUB: not implemented"
	return nil
}

type addRegexPrefixFn func(string) *string

func (i *ingressTranslationIndex) Add(ingress *netv1.Ingress, addRegexPrefix addRegexPrefixFn) {
	_ = "STUB: not implemented"
	return
}

func (i *ingressTranslationIndex) getIngressPathBackend(namespace string, httpIngressPath netv1.HTTPIngressPath) (ingressTranslationMetaBackend, error) {
	_ = "STUB: not implemented"
	return *new(ingressTranslationMetaBackend), nil
}

// Should never happen since the Ingress API validation should catch this.

// IsKongServiceFacade returns true if the given resource reference is a KongServiceFacade.
func IsKongServiceFacade(resource *corev1.TypedLocalObjectReference) bool {
	_ = "STUB: not implemented"
	return false
}

func (i *ingressTranslationIndex) Translate() map[string]kongstate.Service {
	_ = "STUB: not implemented"
	return nil
}

// -----------------------------------------------------------------------------
// Ingress Translation - Private - Metadata
// -----------------------------------------------------------------------------

type ingressTranslationMeta struct {
	parentIngress    client.Object
	ingressNamespace string
	ingressName      string
	ingressUID       string
	ingressHost      string
	ingressTags      []*string
	backend          ingressTranslationMetaBackend
	paths            []netv1.HTTPIngressPath
	addRegexPrefixFn addRegexPrefixFn
}

type ingressPathBackendType string

const (
	ingressPathBackendTypeKongServiceFacade ingressPathBackendType = "KongServiceFacade"
	ingressPathBackendTypeKubernetesService ingressPathBackendType = "KubernetesService"
)

type ingressTranslationMetaBackend struct {
	// backendType is the type of backend. If left empty, it's assumed to be a Kubernetes Service.
	backendType ingressPathBackendType

	// name is the Kubernetes object name of the backend.
	name string

	// port is the port of the backend.
	port kongstate.PortDef

	// parentKongServiceFacade is the parent KongServiceFacade object if the backend is a KongServiceFacade. Otherwise, it's nil.
	parentKongServiceFacade *incubatorv1alpha1.KongServiceFacade
}

func newIngressTranslationMetaBackendForKongServiceFacade(
	name string,
	port kongstate.PortDef,
	parentKongServiceFacade *incubatorv1alpha1.KongServiceFacade,
) ingressTranslationMetaBackend {
	_ = "STUB: not implemented"
	return *new(ingressTranslationMetaBackend)
}

func newIngressTranslationMetaBackendForKubernetesService(
	name string,
	port kongstate.PortDef,
) ingressTranslationMetaBackend {
	_ = "STUB: not implemented"
	return *new(ingressTranslationMetaBackend)
}

// intoKongRouteName constructs a Kong Route name for the ingressTranslationMeta object.
func (b ingressTranslationMetaBackend) intoKongRouteName(ingress k8stypes.NamespacedName, host string) string {
	_ = "STUB: not implemented"
	// For KongServiceFacade backends, Kong Routes are created separately for the following combination
	// `<ingress-namespace>.<ingress-name>.<host>.<service-facade-name>.svc.facade`.
	return ""
}

// Note: in the case of KongServiceFacade, we don't use the port in the Kong Route name
// because KongServiceFacade may only specify one port (unlike Kubernetes Service) so it's not necessary.

// Otherwise, we assume it's a Kubernetes Service and create Kong Routes for the following combination
// `<ingress-namespace>.<ingress-name>.<host>.<service-name>.<service-port>`.

// isServiceFacade returns true if the backend is a KongServiceFacade.
func (b ingressTranslationMetaBackend) isServiceFacade() bool {
	_ = "STUB: not implemented"
	return false
}

func (m *ingressTranslationMeta) translateIntoKongStateService(
	kongServiceName string,
	portDef kongstate.PortDef,
) (kongstate.Service, error) {
	_ = "STUB: not implemented"
	return *new(kongstate.Service), nil
}

// Otherwise, we assume it's a Kubernetes Service.

func (m *ingressTranslationMeta) generateKongServiceName() string {
	_ = "STUB: not implemented"
	return ""
}

// For KongServiceFacade we create one Kong Service per KongServiceFacade.
// The naming pattern is `<facade-namespace>.<facade-name>.svc.facade`.

// For Kubernetes Services, we create one Kong Service per Kubernetes Service + port combination.
// The naming pattern is `<service-namespace>.<service-name>.<service-port>`.

func (m *ingressTranslationMeta) translateIntoKongRoute() *kongstate.Route {
	_ = "STUB: not implemented"
	return nil
}

// '_' is not allowed in host, so we use '_' to replace '*' since '*' is not allowed in Kong.

// -----------------------------------------------------------------------------
// Ingress Translation - Private - Helper Functions
// -----------------------------------------------------------------------------

// TODO this is exported because most of the translator translate functions are still in the translator package. if/when we
// refactor to move them here, this should become private.

// PathsFromIngressPaths takes a path and Ingress path type and returns a set of Kong route paths that satisfy that path
// type. It optionally adds the Kong 3.x regex path prefix for path types that require a regex path. It rejects
// unknown path types with an error.
func PathsFromIngressPaths(httpIngressPath netv1.HTTPIngressPath) []*string {
	_ = "STUB: not implemented"
	return nil
}

// the default case here is mostly to provide a home for this comment: we explicitly do not handle unknown
// PathTypes, and leave it up to the callers if they want to handle empty responses. barring spec changes,
// however, this should not be a concern: Kubernetes rejects any Ingress with an unknown PathType already, so
// none should ever end up here. prior versions of this function returned an error in this case, but it
// should be unnecessary in practice and not returning one simplifies the call chain above (this would be the
// only part of translation that can error)

func flattenMultipleSlashes(path string) string { _ = "STUB: not implemented"; return "" }

// legacyRegexPathExpression is the regular expression used by Kong <3.0 to determine if a path is not a regex.
var legacyRegexPathExpression = regexp.MustCompile(`^[a-zA-Z0-9\.\-_~/%]*$`)

// MaybePrependRegexPrefix takes a path, controller regex prefix, and a legacy heuristic toggle. It returns the path
// with the Kong regex path prefix if it either began with the controller prefix or did not, but matched the legacy
// heuristic, and the heuristic was enabled.
func MaybePrependRegexPrefix(path, controllerPrefix string, applyLegacyHeuristic bool) string {
	_ = "STUB: not implemented"
	return ""
}

// this regex matches if the path _is not_ considered a regex by Kong 2.x

// MaybePrependRegexPrefixForIngressV1Fn returns a function that prepends a regex prefix to a path for a given netv1.Ingress.
func MaybePrependRegexPrefixForIngressV1Fn(ingress *netv1.Ingress, applyLegacyHeuristic bool) func(path string) *string {
	_ = "STUB: not implemented"
	// If the ingress has a regex prefix annotation, use that, otherwise use the controller default.
	return nil
}

type runeType int

const (
	runeTypeEscape runeType = iota
	runeTypeMark
	runeTypeDigit
	runeTypePlain
)

// generateRewriteURIConfig parses uri with SM of four states.
// `runeTypeEscape` indicates `\` encountered and `$` expected, the SM state will transfer
// to `runeTypePlain`.
// `runeTypeMark` indicates `$` encountered and digit expected, the SM state will transfer
// to `runeTypeDigit`.
// `runeTypeDigit` indicates digit encountered and digit expected. If the following
// character is still digit, the SM state will remain unchanged. Otherwise, a new capture
// group will be created and the SM state will transfer to `runeTypePlain`.
// `runeTypePlain` indicates the following character is plain text other than `$` and `\`.
// The former will cause the SM state to transfer to `runeTypeMark` and the latter will
// cause the SM state to transfer to `runeTypeEscape`.
func generateRewriteURIConfig(uri string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// MaybeRewriteURI appends a request-transformer plugin to Kong routes based on
// the value of konghq.com/rewrite annotation configured on related K8s Ingresses.
func MaybeRewriteURI(service *kongstate.Service, rewriteURIEnable bool) error {
	_ = "STUB: not implemented"
	return nil
}
