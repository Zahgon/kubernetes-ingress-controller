package reference

import (
	"fmt"

	"github.com/go-logr/logr"
	"k8s.io/client-go/tools/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/controllers"
)

const (
	IndexNameReferrer = "referrer"
	IndexNameReferent = "referent"
)

// ErrTypeNotObjectReference is the error returned to caller to tell that type of the object stored
// in indexer is not ObjectReference.
// It should not happen in normal use, because only ObjectReference should be added to the indexer.
var ErrTypeNotObjectReference = fmt.Errorf("type of object in indexer is not ObjectReference")

type ObjectReference struct {
	Referrer client.Object
	Referent client.Object
}

// objectKeyFunc returns a k8s object key in the following format:
// group/version,Kind=kind/namespace/name.
// the combination is unique inside a kubernetes cluster.
func objectKeyFunc(obj client.Object) (string, error) {
	_ = "STUB: not implemented"
	// TypeMeta is necessary to generate the correct key for references, but we can't use the original object.
	// controller-runtime's client provides the same object to both predicates and the admission webhook, and can result
	// in a race condition if this uses the original
	return "", nil
}

// CacheIndexers implements a reference cache to store reference relationship between k8s objects
// provided by cache.Indexer. It could do CRUD on reference records when referrer and referent are
// both provided. It can also list reference records by referrer or by referent.
type CacheIndexers struct {
	logger  logr.Logger
	indexer cache.Indexer
}

func NewCacheIndexers(logger logr.Logger) CacheIndexers {
	_ = "STUB: not implemented"
	return *new(CacheIndexers)
}

// ObjectReferenceKeyFunc is the function to transfer the reference relataioships
// between k8s objects. The key is transferred to the following format:
// group/version,Kind=kind/namespace/name:group/version,Kind=kind/namespace/name
// The part before : is from referrer, and after : is from referent.
func ObjectReferenceKeyFunc(obj any) (string, error) { _ = "STUB: not implemented"; return "", nil }

// ObjectReferenceIndexerReferrer is the index function to index by the referrer,
// which returns the index in the following format from referrer:
// group/version,Kind=kind/namespace/name.
func ObjectReferenceIndexerReferrer(obj any) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ObjectReferenceIndexerReferent is the index function to index by the referent,
// which returns index in the following format from referent:
// group/version,Kind=kind/namespace/name.
func ObjectReferenceIndexerReferent(obj any) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// SetObjectReference adds or updates a reference record between referrer and referent in reference cache.
func (c CacheIndexers) SetObjectReference(referrer client.Object, referent client.Object) error {
	_ = "STUB: not implemented"
	return nil
}

// DeleteObjectReference deletes the reference record between referrer and referent from reference cache.
func (c CacheIndexers) DeleteObjectReference(referrer client.Object, referent client.Object) error {
	_ = "STUB: not implemented"
	return nil
}

// ObjectReferred returns true if an object is referenced (being the referent)
// in at least one reference record.
func (c CacheIndexers) ObjectReferred(obj client.Object) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// ListReferencesByReferrer lists all reference records where referrer has the same key
// (GroupVersionKind+NamespacedName, that means the same k8s object).
func (c CacheIndexers) ListReferencesByReferrer(referrer client.Object) ([]*ObjectReference, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListReferencesByReferent lists all reference records referring to the same referent.
func (c CacheIndexers) ListReferencesByReferent(referent client.Object) ([]*ObjectReference, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// DeleteReferencesByReferrer deletes all reference records where referrer has the same key
// (GroupVersionKind+NamespacedName, that means the same k8s object).
// called when a k8s object deleted in cluster, or when we do not care about it anymore.
func (c CacheIndexers) DeleteReferencesByReferrer(referrer client.Object) error {
	_ = "STUB: not implemented"
	return nil
}

// DeleteObjectIfNotReferred deletes object from object cach by dataplaneClient
// the object is not referenced in reference cache.
func (c CacheIndexers) DeleteObjectIfNotReferred(obj client.Object, dataplaneClient controllers.DataPlaneClient) error {
	_ = "STUB: not implemented"
	return nil
}

// ListReferredObjects lists all objects referred by referrer in reference cache.
func (c CacheIndexers) ListReferredObjects(referrer client.Object) ([]client.Object, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListReferrerObjectsByReferent lists all objects that refers to the same referent.
func (c CacheIndexers) ListReferrerObjectsByReferent(referent client.Object) ([]client.Object, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
