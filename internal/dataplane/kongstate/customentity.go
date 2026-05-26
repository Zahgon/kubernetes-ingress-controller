package kongstate

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	"github.com/kong/go-kong/kong/custom"

	configurationv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1alpha1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/failures"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

// EntityFieldType represents type of a Kong entity field.
// possible field types include boolean, integer, number, string, array, set, map, record, json, foreign.
type EntityFieldType string

// These types and field properties are defined upstream in the Kong DAO:
// https://github.com/Kong/kong/blob/3.6.1/kong/db/schema/init.lua#L131-L143
// https://docs.konghq.com/gateway/latest/plugin-development/custom-entities/#define-a-schema

const (
	EntityFieldTypeBoolean EntityFieldType = "boolean"
	EntityFieldTypeInteger EntityFieldType = "integer"
	EntityFieldTypeNumber  EntityFieldType = "number"
	EntityFieldTypeString  EntityFieldType = "string"
	EntityFieldTypeSet     EntityFieldType = "set"
	EntityFieldTypeArray   EntityFieldType = "array"
	EntityFieldTypeMap     EntityFieldType = "map"
	EntityFieldTypeRecord  EntityFieldType = "record"
	EntityFieldTypeJSON    EntityFieldType = "json"
	// EntityFieldTypeForeign means that this field refers to another entity by the key (typically ID).
	EntityFieldTypeForeign EntityFieldType = "foreign"
)

type EntityField struct {
	// Name is the name of the field.
	Name string `json:"name"`
	// Type stands for the type of the field.
	Type EntityFieldType `json:"type"`
	// Required is true means that the field must present in the entity.
	Required bool `json:"required,omitempty"`
	// Auto is true means that the field is automatically generated when it is created in Kong gateway.
	Auto bool `json:"auto,omitempty"`
	// UUID is true means that the field is in UUID format.
	UUID bool `json:"uuid,omitempty"`
	// Default is the default value of the field when it is not given.
	Default any `json:"default,omitempty"`
	// Reference is the type referring entity when the field is "foreign" to refer to another entity.
	Reference string `json:"reference,omitempty"`
	// Other attributes in field metadata that do not affect validation and translation are omitted.
}

// EntitySchema is the schema of an entity.
type EntitySchema struct {
	Fields map[string]EntityField
}

// ExtractEntityFieldDefinitions extracts the fields in response of retrieving entity schema from Kong gateway
// and fill the definition of each field in the `Fields` map of returning value.
func ExtractEntityFieldDefinitions(schema kong.Schema) EntitySchema {
	_ = "STUB: not implemented"
	return *new(EntitySchema)
}

// IsKnownEntityType returns true if the entities of the type are "standard" and processed elsewhere in KIC.
func IsKnownEntityType(entityType string) bool { _ = "STUB: not implemented"; return false }

// Types of standard Kong entities that are processed elsewhere in KIC.
// So the entities cannot be specified via KongCustomEntity types.

// KongCustomEntityCollection is a collection of custom Kong entities with the same type.
type KongCustomEntityCollection struct {
	// Schema is the Schema of the entity.
	Schema EntitySchema `json:"-"`
	// Entities is the list of entities in the collection.
	Entities []CustomEntity
}

// CustomEntity saves content of a Kong custom entity with the pointer to the k8s resource translating to it.
type CustomEntity struct {
	custom.Object
	// K8sKongCustomEntity refers to the KongCustomEntity resource that translate to it.
	K8sKongCustomEntity *configurationv1alpha1.KongCustomEntity
	// ForeignEntityIDs stores the IDs of the foreign Kong entities attached to the entity.
	ForeignEntityIDs map[kong.EntityType]string
}

// SchemaService is the interface to fetch the schema of a Kong entity by its type.
// Used for fetching schema of custom entity for filling "foreign" field referring to other entities.
// It can also validate an entity against its schema.
type SchemaService interface {
	Get(ctx context.Context, entityType string) (kong.Schema, error)
	Validate(ctx context.Context, entityType kong.EntityType, entity any) (bool, string, error)
}

type entityForeignFieldValue struct {
	fieldName         string
	foreignEntityType kong.EntityType
	foreignEntityID   string
}

// FillCustomEntities fills custom entities in KongState.
func (ks *KongState) FillCustomEntities(
	ctx context.Context,
	logger logr.Logger,
	s store.Storer,
	failuresCollector *failures.ResourceFailuresCollector,
	schemaService SchemaService,
	workspace string,
) {
	_ = "STUB: not implemented"
	return
}

// Fetch relations between plugins and services/routes/consumers and store the pointer to translated Kong entities.
// Used for fetching entity referred by a custom entity and fill the ID of referred entity.

// reject the custom entity if its type is in "known" entity types that are already processed.

// Fetch the entity schema.

// Fill the "foreign" fields if the entity has such fields referencing services/routes/consumers.
// First Find out possible foreign field combinations attached to the KCE resource.

// generate Kong entities from the fields in the KCE itself and attached foreign entities.

// AddCustomEntity adds a custom entity into the collection of its type.
func (ks *KongState) AddCustomEntity(entityType string, schema EntitySchema, e CustomEntity) {
	_ = "STUB: not implemented"
	return
}

// Put the entity into the custom collection to store the entities of its type.

// CustomEntityTypes returns types of translated custom entities included in the KongState.
func (ks *KongState) CustomEntityTypes() []string { _ = "STUB: not implemented"; return nil }

// fetchEntitySchema fetches schema of an entity by its type and stores the schema in its custom entity collection
// as a cache to avoid excessive calling of Kong admin APIs.
func (ks *KongState) fetchEntitySchema(ctx context.Context, schemaService SchemaService, entityType string) (EntitySchema, error) {
	_ = "STUB: not implemented"
	return *new(EntitySchema), nil
}

// Use `context.Background()` here because `BuildKongConfig` does not provide a context.

// sortCustomEntities sorts the custom entities of each type.
// Since there may not be a consistent field to identify an entity, here we sort them by the k8s namespace/name.
func (ks *KongState) sortCustomEntities() { _ = "STUB: not implemented"; return }

// Compare namespace first.

// If namespace are the same, compare names.

// Namespace and name are all the same.
// This means the two entities are generated from the same KCE resource but attached to different foreign entities.
// So we need to compare foreign entities.

// Compare IDs of attached entities in services, routes, consumers order.

// Should not reach here when k8s namespace/names are the same, and foreign entities are also the same.
// This means we generated two Kong entities from one KCE (and attached to the same foreign entities if any).

func findCustomEntityRelatedPlugin(logger logr.Logger, cacheStore store.Storer, k8sEntity *configurationv1alpha1.KongCustomEntity) (string, bool, error) {
	_ = "STUB: not implemented"
	// Find referred entity via the plugin in its spec.parentRef.
	// Then we can fetch the referred service/route/consumer from the reference relations of the plugin.
	return "", false, nil
}

// Abort if the parentRef is empty or does not refer to a plugin.

// Extract the plugin key to get the plugin relations.

// if the namespace in parentRef is not same as the namespace of KCE itself, check if the reference is allowed by ReferenceGrant.

func findCustomEntityForeignFields(
	logger logr.Logger,
	cacheStore store.Storer,
	k8sEntity *configurationv1alpha1.KongCustomEntity,
	schema EntitySchema,
	pluginRelEntities PluginRelatedEntitiesRefs,
	workspace string,
) ([][]entityForeignFieldValue, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Get the relations with other entities of the plugin.

// end of switch

// TODO: Here we inherited the logic of generating combinations of attached foreign entities for plugins.
// Actually there are no such case that a custom entity required multiple "foreign" fields in current Kong plugins.
// So it is still uncertain how to generate foreign field combinations for custom entities.

// generateCustomEntities generates Kong entities from KongCustomEntity resource and combinations of attached foreign entities.
// If the KCE is attached to any foreign entities, it generates one entity per combination of foreign entities.
// If the KCE is not attached, generate one entity for itself.
func generateCustomEntities(
	entity *configurationv1alpha1.KongCustomEntity,
	foreignFieldCombinations [][]entityForeignFieldValue,
) ([]CustomEntity, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Unmarshal the fields of the entity to have a fresh copy for each combination as we may modify them.

// If there are any foreign fields, generate one entity per each foreign entity combination.

// Fill the fields referring to foreign entities.

// Save the referred foreign entity IDs for sorting.

// Otherwise (no foreign fields), generate a single entity.
