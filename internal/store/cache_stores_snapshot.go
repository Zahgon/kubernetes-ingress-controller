package store

import (
	"hash"

	"k8s.io/client-go/tools/cache"
)

// TakeSnapshot takes a snapshot of the CacheStores.
func (c CacheStores) TakeSnapshot() (CacheStores, error) {
	_ = "STUB: not implemented"
	return *new(CacheStores), nil
}

// Create a fresh CacheStores instance to store the snapshot
// in the c.takeSnapshot method. It happens here because it's
// not required to be guarded by a lock.

// SnapshotHash is type that represents a hash of the snapshot.
// It's a base32 encoded string of the sha256 hash of the snapshot.
// It's printable and human-readable.
type SnapshotHash string

// SnapshotHashEmpty is a constant that represents an empty snapshot hash.
const SnapshotHashEmpty SnapshotHash = ""

func newHashCalculator() hashCalculator { _ = "STUB: not implemented"; return *new(hashCalculator) }

type hashCalculator struct {
	calc hash.Hash
}

func (hc hashCalculator) Write(s string) { _ = "STUB: not implemented"; return }

func (hc hashCalculator) Get() SnapshotHash { _ = "STUB: not implemented"; return *new(SnapshotHash) }

// TakeSnapshotIfChanged takes a snapshot of the CacheStores if the hash of the current state
// differs from the hash of the previous snapshot supplied as an argument (to make and initial
// just pass empty string). When error is not nil discard all other return values.
// When newHash is empty it means that the snapshot hasn't been taken - returned snapshot is
// meaningless. This is a situation when hash of the current state is the same as the hash of
// the previous snapshot supplied as an argument.
func (c CacheStores) TakeSnapshotIfChanged(previousSnapshotHash SnapshotHash) (
	snapshot CacheStores,
	newHash SnapshotHash,
	err error,
) {
	_ = "STUB: not implemented"
	return *new(CacheStores), *new(SnapshotHash), nil
}

// Initialize all variables that don't need to be guarded by a lock.

// Compute the hash of the current store.

// Underlying store is implemented a thread-safe map so for method List() it doesn't maintain order of items.
// To successfully calculate hash we need to sort the items.

// UID is unique for each object in Kubernetes and ResourceVersion reflects the version of the object.

// Strings have to be used instead of byte slices, because Cmp.Ordered has to be satisfied.

// Encode the hash to base32 string to make it human-readable.

// If the hash of the current state is the same as the hash of the previous snapshot, return an empty snapshot.

// Take a snapshot of the current state as the hash of the current state differs from the previous one.

// takeSnapshot iterates over all stores and add a deep copy of each object to the snapshot.
// It's up to the caller to ensure that the CacheStore from listOfStores has been derived is
// not modified while the snapshot is being taken, also supplying a pointer to the properly
// constructed CacheStore as an argument which when error is nil, will contain the snapshot.
func takeSnapshot(snapshot *CacheStores, listOfStores []cache.Store) error {
	_ = "STUB: not implemented"
	return nil
}
