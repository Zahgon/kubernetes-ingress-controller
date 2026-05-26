package store

import (
	"k8s.io/apimachinery/pkg/runtime"
)

//go:generate go run ../../hack/generators/cache-stores

// NewCacheStoresFromObjYAML provides a new CacheStores object given any number of byte arrays containing
// YAML Kubernetes objects. An error is returned if any provided YAML was not a valid Kubernetes object.
func NewCacheStoresFromObjYAML(objs ...[]byte) (c CacheStores, err error) {
	_ = "STUB: not implemented"
	return *new(CacheStores), nil
}

// NewCacheStoresFromObjs provides a new CacheStores object given any number of Kubernetes
// objects that should be pre-populated. This function will sort objects into the appropriate
// sub-storage (e.g. IngressV1, TCPIngress, e.t.c.) but will produce an error if any of the
// input objects are erroneous or otherwise unusable as Kubernetes objects.
func NewCacheStoresFromObjs(objs ...runtime.Object) (CacheStores, error) {
	_ = "STUB: not implemented"
	return *new(CacheStores), nil
}

// CacheStoresLockNotInitializedError is returned when the RW lock in the cache stores is nil.
// It indicates that the CacheStores may not be correctly initialized.
type CacheStoresLockNotInitializedError struct{}

var _ error = CacheStoresLockNotInitializedError{}

func (e CacheStoresLockNotInitializedError) Error() string { _ = "STUB: not implemented"; return "" }

// Available returns whether the cache is correctly initialized and available for loading/storing objects.
// When the lock or any of the stores in `nil`, it returns false.
func (c CacheStores) Available() bool { _ = "STUB: not implemented"; return false }
