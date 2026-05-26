package diagnostics

import (
	"container/list"

	"github.com/kong/go-database-reconciler/pkg/diff"
)

// GeneratedEntity is basic name and type metadata about a Kong gateway entity.
type GeneratedEntity struct {
	// Name is the name of the entity.
	Name string `json:"name"`
	// Kind is the type of entity.
	Kind string `json:"kind"`
}

// ConfigDiff holds a config update, including its config hash, the rough timestamp when the controller completed
// sending it to the gateway, and the entities that changed in the course of reconciling the config state.
type ConfigDiff struct {
	Hash      string       `json:"hash"`
	Entities  []EntityDiff `json:"entities"`
	Timestamp string       `json:"timestamp"`
}

// EntityDiff is an individual entity change. It includes the entity metadata, the action performed during
// reconciliation, and the diff string for update actions.
type EntityDiff struct {
	Generated GeneratedEntity `json:"kongEntity"`
	Action    string          `json:"action"`
	Diff      string          `json:"diff,omitempty"`
}

// NewEntityDiff creates a diagnostic entity diff.
func NewEntityDiff(diff string, action string, entity diff.Entity) EntityDiff {
	_ = "STUB: not implemented"
	return *new(EntityDiff)
}

// diffMap holds DB mode diff history.
type diffMap struct {
	diffs     map[string]ConfigDiff
	hashQueue *list.List
	length    int
	times     map[string]string
	latest    string
}

func newDiffMap(length int) diffMap { _ = "STUB: not implemented"; return *new(diffMap) }

// Update adds a diff to the diffMap.
// If the diffMap holds the maximum number of diffs in history, it removes the oldest diff.
func (d *diffMap) Update(diff ConfigDiff) { _ = "STUB: not implemented"; return }

// Latest returns the newest diff hash.
func (d *diffMap) Latest() string {
	_ = "STUB: not implemented"

	// ByHash returns the diff array matching the given hash.
	return ""
}

func (d *diffMap) ByHash(hash string) (ConfigDiff, bool) {
	_ = "STUB: not implemented"
	return *new(ConfigDiff), false
}

// TimeByHash returns the diff timestamp matching the given hash.
func (d *diffMap) TimeByHash(hash string) string { _ = "STUB: not implemented"; return "" }

// DiffIndex maps a hash to its timestamp.
type DiffIndex struct {
	// ConfigHash is the config hash for the associated diff.
	ConfigHash string `json:"hash"`
	Timestamp  string `json:"timestamp"`
}

// Available returns a list of cached diff hashes and their associated timestamps.
func (d *diffMap) Available() []DiffIndex { _ = "STUB: not implemented"; return nil }

// Len returns the number of cached diffs.
func (d *diffMap) Len() int { _ = "STUB: not implemented"; return 0 }
