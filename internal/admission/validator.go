package admission

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	corev1 "k8s.io/api/core/v1"
	netv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"
	configurationv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1alpha1"
	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/annotations"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// KongValidator validates Kong entities.
type KongValidator interface {
	ValidateConsumer(ctx context.Context, consumer configurationv1.KongConsumer) (bool, string, error)
	ValidateConsumerGroup(ctx context.Context, consumerGroup configurationv1beta1.KongConsumerGroup) (bool, string, error)
	ValidatePlugin(ctx context.Context, plugin configurationv1.KongPlugin, overrideSecrets []*corev1.Secret) (bool, string, error)
	ValidateClusterPlugin(ctx context.Context, plugin configurationv1.KongClusterPlugin, overrideSecrets []*corev1.Secret) (bool, string, error)
	ValidateVault(ctx context.Context, vault configurationv1alpha1.KongVault) (bool, string, error)
	ValidateCustomEntity(ctx context.Context, entity configurationv1alpha1.KongCustomEntity) (bool, string, error)
	ValidateCredential(ctx context.Context, secret corev1.Secret) (bool, string)
	ValidateGateway(ctx context.Context, gateway gatewayapi.Gateway) (bool, string, error)
	ValidateHTTPRoute(ctx context.Context, httproute gatewayapi.HTTPRoute) (bool, string, error)
	ValidateIngress(ctx context.Context, ingress netv1.Ingress) (bool, string, error)
}

// AdminAPIServicesProvider provides KongHTTPValidator with Kong Admin API services that are needed to perform
// validation against entities stored by the Gateway.
type AdminAPIServicesProvider interface {
	GetConsumersService() (kong.AbstractConsumerService, bool)
	GetPluginsService() (kong.AbstractPluginService, bool)
	GetConsumerGroupsService() (kong.AbstractConsumerGroupService, bool)
	GetInfoService() (kong.AbstractInfoService, bool)
	GetRoutesService() (kong.AbstractRouteService, bool)
	GetVaultsService() (kong.AbstractVaultService, bool)
	GetSchemasService() (kong.AbstractSchemaService, bool)
}

// ConsumerGetter is an interface for retrieving KongConsumers.
type ConsumerGetter interface {
	ListAllConsumers(ctx context.Context) ([]configurationv1.KongConsumer, error)
}

// SecretGetterWithOverride returns the override secrets in the list if the namespace and name matches,
// or use the nested secretGetter to fetch the secret otherwise.
// Used for validating changes of secrets to override existing the one in cache with the one to be updated.
type SecretGetterWithOverride struct {
	overrideSecrets map[k8stypes.NamespacedName]*corev1.Secret
	secretGetter    kongstate.SecretGetter
}

var _ kongstate.SecretGetter = &SecretGetterWithOverride{}

func (s *SecretGetterWithOverride) GetSecret(namespace, name string) (*corev1.Secret, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewSecretGetterWithOverride returns a secret getter with given override secrets.
func NewSecretGetterWithOverride(s kongstate.SecretGetter, overrideSecrets []*corev1.Secret) *SecretGetterWithOverride {
	_ = "STUB: not implemented"
	return nil
}

// KongHTTPValidator implements KongValidator interface to validate Kong
// entities using the Admin API of Kong.
type KongHTTPValidator struct {
	Logger                   logr.Logger
	SecretGetter             kongstate.SecretGetter
	ConsumerGetter           ConsumerGetter
	Storer                   store.Storer
	ManagerClient            client.Client
	AdminAPIServicesProvider AdminAPIServicesProvider
	TranslatorFeatures       translator.FeatureFlags

	ingressClassMatcher   func(*metav1.ObjectMeta, string, annotations.ClassMatching) bool
	ingressV1ClassMatcher func(*netv1.Ingress, annotations.ClassMatching) bool
}

// NewKongHTTPValidator provides a new KongHTTPValidator object provided
// a controller-runtime client which will be used to retrieve reference objects
// such as consumer credentials secrets. If you do not pass a cached client
// here, the performance of this validator can get very poor at high scales.
func NewKongHTTPValidator(
	logger logr.Logger,
	managerClient client.Client,
	ingressClass string,
	servicesProvider AdminAPIServicesProvider,
	translatorFeatures translator.FeatureFlags,
	storer store.Storer,
) KongHTTPValidator {
	_ = "STUB: not implemented"
	return *new(KongHTTPValidator)
}

// ValidateConsumer checks if consumer has a Username and a consumer with
// the same username doesn't exist in Kong.
// If an error occurs during validation, it is returned as the last argument.
// The first boolean communicates if the consumer is valid or not and string
// holds a message if the entity is not valid.
func (validator KongHTTPValidator) ValidateConsumer(
	ctx context.Context,
	consumer configurationv1.KongConsumer,
) (bool, string, error) {
	_ = "STUB: not implemented"
	// ignore consumers that are being managed by another controller
	return false, "", nil
}

// if there are no credentials for this consumer, there's no need to move on
// to credentials validation.

// pull all the managed consumers in order to build a validation index of
// credentials so that the consumers credentials references can be validated.

// retrieve the consumer's credentials secrets to validate them with the index

// retrieve the credentials secret

// do the basic credentials validation

// if valid, store it so we can index it for upcoming constraints validation

// later we'll build a global index of all credentials which is needed to
// validate unique key constraints. That index should omit the secrets that
// are referenced by this consumer to avoid duplication.

// unique constraints on consumer credentials are global to all consumers
// and credentials, so we must build an index based on all existing credentials.
// we ignore the secrets referenced by this consumer so that the index is not
// testing them against themselves.

// validate the consumer's credentials against the index of all managed
// credentials to ensure they're not in violation of any unique constraints.

// do the unique constraints validation of the credentials using the credentials index

func (validator KongHTTPValidator) ValidateConsumerGroup(
	ctx context.Context,
	consumerGroup configurationv1beta1.KongConsumerGroup,
) (bool, string, error) {
	_ = "STUB: not implemented"
	// Ignore ConsumerGroups that are being managed by another controller.
	return false, "", nil
}

// This check forbids consumer group creation if the license is invalid or missing.
// There is no other way to robustly check the validity of a license than actually trying an enterprise feature.

// This is the case when consumer group is not supported (Kong OSS) and previous version
// check (if !version.IsKongGatewayEnterprise()) has been omitted due to a parsing error.

// ValidateCredential checks if the secret contains a credential meant to
// be installed in Kong. If so, then it verifies if all the required fields
// are present in it or not. If valid, it returns true with an empty string,
// else it returns false with the error message. If an error happens during
// validation, error is returned.
func (validator KongHTTPValidator) ValidateCredential(ctx context.Context, secret corev1.Secret) (bool, string) {
	_ = "STUB: not implemented"
	// If the secret doesn't specify a credential type it's not a credentials secret. We shouldn't actually reach this
	// codepath in practice because such secrets will be filtered out by the webhook secrets objectSelector and ignored.
	// However, installs could potentially use an outdated webhook definition. Prior to 3.2 we only filtered in code and
	// used a blanket selector.
	return false, ""
}

// If we know it's a credentials secret, we can ensure its base-level validity.

// Credentials are validated further for unique key constraints only if they are referenced by a managed consumer
// in the namespace, as such we pull a list of all consumers from the cached client to determine
// if the credentials are referenced.

// Verify whether this secret is referenced by any managed consumer.

// If no managed consumers reference this secret, its considered unmanaged, and we don't validate it
// unless it becomes referenced by a managed consumer at a later time.

// If base-level validation passed and the credential is referenced by a consumer,
// we move on to create an index of all managed credentials so that we can verify that
// the updates to this secret are not in violation of any unique key constraints.

// The index is built, now validate that the newly updated secret
// is not in violation of any constraints.

// ValidatePlugin checks if k8sPlugin is valid. It does so by performing
// an HTTP request to Kong's Admin API entity validation endpoints.
// If an error occurs during validation, it is returned as the last argument.
// The first boolean communicates if k8sPluign is valid or not and string
// holds a message if the entity is not valid.
func (validator KongHTTPValidator) ValidatePlugin(
	ctx context.Context,
	k8sPlugin configurationv1.KongPlugin,
	overrideSecrets []*corev1.Secret,
) (bool, string, error) {
	_ = "STUB: not implemented"
	return false, "", nil
}

// ValidateClusterPlugin transfers relevant fields from a KongClusterPlugin into a KongPlugin and then returns
// the result of ValidatePlugin for the derived KongPlugin.
func (validator KongHTTPValidator) ValidateClusterPlugin(
	ctx context.Context,
	k8sPlugin configurationv1.KongClusterPlugin,
	overrideSecrets []*corev1.Secret,
) (bool, string, error) {
	_ = "STUB: not implemented"
	return false, "", nil
}

func (validator KongHTTPValidator) ValidateGateway(
	ctx context.Context, gateway gatewayapi.Gateway,
) (bool, string, error) {
	_ = "STUB: not implemented"
	// validate the gatewayclass reference
	return false, "", nil
}

// not managed by this controller

// validate whether the gatewayclass is a supported class, if not
// then this gateway belongs to another controller.

func (validator KongHTTPValidator) ValidateHTTPRoute(
	ctx context.Context, httproute gatewayapi.HTTPRoute,
) (bool, string, error) {
	_ = "STUB: not implemented"
	return false, "", nil
}

func (validator KongHTTPValidator) ValidateIngress(
	ctx context.Context, ingress netv1.Ingress,
) (bool, string, error) {
	_ = "STUB: not implemented"
	// Ignore Ingresses that are being managed by another controller.
	return false, "", nil
}

type routeValidator interface {
	Validate(context.Context, *kong.Route) (bool, string, error)
}

type noOpRoutesValidator struct{}

func (noOpRoutesValidator) Validate(_ context.Context, _ *kong.Route) (bool, string, error) {
	_ = "STUB: not implemented"
	return false, "", nil
}

func (validator KongHTTPValidator) ValidateVault(ctx context.Context, k8sKongVault configurationv1alpha1.KongVault) (bool, string, error) {
	_ = "STUB: not implemented"
	// Ignore KongVaults that are being managed by another controller.
	return false, "", nil
}

// list existing KongVaults and reject if the spec.prefix is duplicate with another `KongVault`.

// -----------------------------------------------------------------------------
// KongHTTPValidator - Private Methods
// -----------------------------------------------------------------------------

func (validator KongHTTPValidator) listManagedConsumers(ctx context.Context) ([]*configurationv1.KongConsumer, error) {
	_ = "STUB: not implemented"
	// Gather a list of all consumers from the cached client.
	return nil, nil
}

// Reduce the consumer set to consumers managed by this controller.

// ignore consumers (and subsequently secrets) that are managed by other controllers

func (validator KongHTTPValidator) ensureConsumerDoesNotExistInGateway(ctx context.Context, username string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// verify that the consumer is not already present in the data-plane

// if there's no client, do not verify existence with data-plane as there's none available

func (validator KongHTTPValidator) validatePluginAgainstGatewaySchema(ctx context.Context, plugin kong.Plugin) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// if there's no client, do not verify with data-plane as there's none available

func (validator KongHTTPValidator) validateVaultAgainstGatewaySchema(ctx context.Context, vault kong.Vault) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

type managerClientSecretGetter struct {
	managerClient client.Client
}

func (m *managerClientSecretGetter) GetSecret(namespace, name string) (*corev1.Secret, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type managerClientConsumerGetter struct {
	managerClient client.Client
}

func (m *managerClientConsumerGetter) ListAllConsumers(ctx context.Context) ([]configurationv1.KongConsumer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (validator KongHTTPValidator) ValidateCustomEntity(ctx context.Context, entity configurationv1alpha1.KongCustomEntity) (bool, string, error) {
	_ = "STUB: not implemented"
	return false, "", nil
}

// If the spec.contollerName does not match the ingress class name,
// and the ingress class annotation does not match the ingress class name either,
// ignore it as it is not controlled by the controller.

// Skip validation on Kong gateway if we do not have available client.

// Retrieve the schema of the entity from Kong gateway.

// Extract field definitions from the response of getting the schema of the entity.

// Fill in fields that are "foreign" and required if there are such fields.

// Fill in an arbitrary UUID if the entity requires a reference to a foreign key.
// This format of foreign reference in entities should satisfy most of foreign fields in entities(services/routes/consumers/...).
// The admission webhook needs a placeholder value because the actual value isn't present in the KongCustomEntity spec.
// It will be derived from the resource(s) used by the parent KongPlugin during translation.

// validate the custom entity against Kong gateway.
