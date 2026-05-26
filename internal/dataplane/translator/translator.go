package translator

import (
	"context"

	"github.com/blang/semver/v4"
	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	"sigs.k8s.io/controller-runtime/pkg/client"

	dpconf "github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/config"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/failures"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/license"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// -----------------------------------------------------------------------------
// Translator - Public Constants and Package Variables
// -----------------------------------------------------------------------------

const KindGateway = gatewayapi.Kind("Gateway")

// -----------------------------------------------------------------------------
// Translator - Public Types
// -----------------------------------------------------------------------------

// FeatureFlags are used to control the behavior of the translator.
type FeatureFlags struct {
	// ReportConfiguredKubernetesObjects turns on object reporting for this translator:
	// each subsequent call to BuildKongConfig() will track the Kubernetes objects which
	// were successfully translated.
	ReportConfiguredKubernetesObjects bool

	// ExpressionRoutes indicates whether to translate Kubernetes objects to expression based Kong Routes.
	ExpressionRoutes bool

	// EnterpriseEdition indicates whether to translate objects that are only available in the Kong enterprise edition.
	EnterpriseEdition bool

	// FillIDs enables the translator to fill in the IDs fields of Kong entities - Services, Routes, and Consumers - based
	// on their names. It ensures that IDs remain stable across restarts of the controller.
	FillIDs bool

	// RewriteURIs enables the translator to translate the konghq.com/rewrite annotation to the proper set of Kong plugins.
	RewriteURIs bool

	// KongServiceFacade indicates whether we should support KongServiceFacades as Ingress backends.
	KongServiceFacade bool

	// KongCustomEntity indicates whether we should support translating custom entities from KongCustomEntity CRs.
	KongCustomEntity bool

	// CombinedServicesFromDifferentHTTPRoutes indicates whether we should combine rules from different HTTPRoutes
	// that are sharing the same combination of backends to one Kong service.
	CombinedServicesFromDifferentHTTPRoutes bool

	// SupportRedirectPlugin indicates whether the Kong gateway supports the `redirect` plugin.
	// This is supported starting with Kong 3.9.
	// If `redirect` plugin is supported, we will translate the `requestRedirect` filter to `redirect` plugin
	// so preserving paths of request in the redirect response can be supported.
	SupportRedirectPlugin bool
}

func NewFeatureFlags(
	featureGates managercfg.FeatureGates,
	routerFlavor dpconf.RouterFlavor,
	updateStatusFlag bool,
	enterpriseEdition bool,
	supportRedirectPlugin bool,
	combinedServicesFromDifferentHTTPRoutes bool,
) FeatureFlags {
	_ = "STUB: not implemented"
	return *new(FeatureFlags)
}

// SchemaServiceProvider returns a kong schema service required for translating custom entities.
type SchemaServiceProvider interface {
	GetSchemaService() kong.AbstractSchemaService
}

// Translator translates Kubernetes objects and configurations into their
// equivalent Kong objects and configurations, producing a complete
// state configuration for the Kong Admin API.
type Translator struct {
	logger        logr.Logger
	storer        store.Storer
	workspace     string
	licenseGetter license.Getter
	kongVersion   semver.Version
	featureFlags  FeatureFlags

	// schemaServiceProvider provides the schema service required for fetching schemas of custom entities.
	schemaServiceProvider SchemaServiceProvider
	customEntityTypes     []string

	failuresCollector          *failures.ResourceFailuresCollector
	translatedObjectsCollector *ObjectsCollector

	clusterDomain         string
	enableDrainSupport    bool
	gatewayControllerName string
}

// Config is a configuration for the Translator.
type Config struct {
	// EnableDrainSupport indicates whether the translator should support draining endpoints.
	EnableDrainSupport bool

	// ClusterDomain is the cluster domain used for translating Kubernetes objects.
	ClusterDomain string

	// GatewayControllerName is the gateway controller name used by KIC.
	// GatewayClasses with this controller name in spec.ControllerName are managed by KIC, otherwise they are managed by other  (like Kong Operator).
	GatewayControllerName string
}

// NewTranslator produces a new Translator object provided a logging mechanism
// and a Kubernetes object store.
func NewTranslator(
	logger logr.Logger,
	storer store.Storer,
	workspace string,
	kongVersion semver.Version,
	featureFlags FeatureFlags,
	schemaServiceProvider SchemaServiceProvider,
	config Config,
) (*Translator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If the feature flag is enabled, create a new collector for translated objects.

// -----------------------------------------------------------------------------
// Translator - Public Methods
// -----------------------------------------------------------------------------

// KongConfigBuildingResult is a result of Translator.BuildKongConfig method.
type KongConfigBuildingResult struct {
	// KongState is the Kong configuration used to configure the Gateway(s).
	KongState *kongstate.KongState

	// TranslationFailures is a list of resource failures that occurred during parsing.
	// They should be used to provide users with feedback on Kubernetes objects validity.
	TranslationFailures []failures.ResourceFailure

	// ConfiguredKubernetesObjects is a list of Kubernetes objects that were successfully translated.
	ConfiguredKubernetesObjects []client.Object
}

// UpdateCache updates the store cache used by the translator.
// This method can be used to swap the cache with another one (e.g. the last valid snapshot).
func (t *Translator) UpdateCache(c store.CacheStores) { _ = "STUB: not implemented"; return }

// BuildKongConfig creates a Kong configuration from Ingress and Custom resources
// defined in Kubernetes.
func (t *Translator) BuildKongConfig() KongConfigBuildingResult {
	_ = "STUB: not implemented"
	return *new(KongConfigBuildingResult)
}

// Translate and merge all rules together from all Kubernetes API sources

// populate any Kubernetes Service objects relevant objects and get the
// services to be skipped because of annotations inconsistency

// add the routes and services to the state

// generate Upstreams and Targets from service defs
// update ServiceNameToServices with resolved ports (translating any name references to their number, as Kong
// services require a number)

// if the service doesn't need to be skipped, then add it to the
// list of services.

// merge KongIngress with Routes, Services and Upstream

// generate consumers and credentials

// generate vaults

// process consumer groups

// process annotation plugins

// process custom entities

// Register successcully translated KCEs to set the status of these KCEs.

// Update types of translated custom entities in the round of translation
// for dumping them from Kong gateway in config fetcher,
// because running full build of Kong configuration to get KongState is a heavy operation.

// generate Certificates and SNIs

// note that ingress-derived certificates will take precedence over gateway-derived certificates for SNI assignment

// re-fill client certificate IDs of services after certificates are merged.

// populate CA certificates in Kong

// generate IDs for Kong entities

// -----------------------------------------------------------------------------
// Translator - Public Methods - Other Optional Features
// -----------------------------------------------------------------------------

// InjectLicenseGetter sets a license getter to be used by the translator.
func (t *Translator) InjectLicenseGetter(licenseGetter license.Getter) {
	_ = "STUB: not implemented"
	return
}

func (t *Translator) CustomEntityTypes() []string { _ = "STUB: not implemented"; return nil }

// -----------------------------------------------------------------------------
// Translator - Private Methods
// -----------------------------------------------------------------------------

// registerTranslationFailure should be called when any Kubernetes object translation failure is encountered.
func (t *Translator) registerTranslationFailure(reason string, causingObjects ...client.Object) {
	_ = "STUB: not implemented"
	return
}

func (t *Translator) popTranslationFailures() []failures.ResourceFailure {
	_ = "STUB: not implemented"
	return nil
}

// registerSuccessfullyTranslatedObject should be called when any Kubernetes object is successfully translated.
// It collects the object for reporting purposes.
func (t *Translator) registerSuccessfullyTranslatedObject(obj client.Object) {
	_ = "STUB: not implemented"
	return
}

// popConfiguredKubernetesObjects provides a list of all the Kubernetes objects
// that have been successfully translated as part of BuildKongConfig() call so far.
func (t *Translator) popConfiguredKubernetesObjects() []client.Object {
	_ = "STUB: not implemented"
	return nil
}

// UnavailableSchemaService is a fake schema service used when no gateway admin API clients available.
// It always returns error in its Get and Validate methods.
type UnavailableSchemaService struct{}

var _ kong.AbstractSchemaService = UnavailableSchemaService{}

func (s UnavailableSchemaService) Get(_ context.Context, _ string) (kong.Schema, error) {
	_ = "STUB: not implemented"
	return *new(kong.Schema), nil
}

func (s UnavailableSchemaService) Validate(_ context.Context, _ kong.EntityType, _ any) (bool, string, error) {
	_ = "STUB: not implemented"
	return false, "", nil
}
