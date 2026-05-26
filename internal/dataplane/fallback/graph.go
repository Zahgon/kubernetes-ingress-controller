package fallback

import (
	"github.com/dominikbraun/graph"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// ConfigGraph is a graph representation of the Kubernetes resources kept in the cache.
// Vertices are objects, edges are dependencies between objects (dependency -> dependant).
// It allows to quickly determine which objects are affected by traversing the graph from
// the affected object to its dependants.
//
// If you want to extend the graph with a new object type, you need to ensure ResolveDependencies
// function is implemented for that object type. If your object type has no dependencies, you can ignore it.
type ConfigGraph struct {
	graph graph.Graph[ObjectHash, client.Object]
}

func NewConfigGraph() *ConfigGraph { _ = "STUB: not implemented"; return nil }

// ObjectHash is a unique identifier for a given object that is used as a vertex key in the graph.
// It could consist of the object's UID only, but we also include the object's kind, namespace and name
// to make it easier to debug and understand the graph.
type ObjectHash struct {
	// UID is the unique identifier of the object.
	UID k8stypes.UID

	// Group is the object's group.
	Group string
	// Kind is the object's Kind.
	Kind string
	// Namespace is the object's Namespace.
	Namespace string
	// Name is the object's Name.
	Name string
}

// String returns a string representation of the ObjectHash. It intentionally does not include the UID
// as it is not human-readable and is not necessary for debugging purposes.
func (h ObjectHash) String() string { _ = "STUB: not implemented"; return "" }

// GetObjectHash is a function that returns a unique identifier for a given object that is used as a
// vertex key in the graph.
func GetObjectHash(obj client.Object) ObjectHash {
	_ = "STUB: not implemented"
	return *new(ObjectHash)
}

// AddVertex adds a vertex to the graph.
func (g *ConfigGraph) AddVertex(obj client.Object) error { _ = "STUB: not implemented"; return nil }

// AddEdge adds an edge between two vertices in the graph.
func (g *ConfigGraph) AddEdge(from, to ObjectHash) error { _ = "STUB: not implemented"; return nil }

// AdjacencyMap is a map of object hashes to their neighbours' hashes.
type AdjacencyMap map[ObjectHash][]ObjectHash

// AdjacencyMap returns a map of object hashes to their neighbours' hashes.
func (g *ConfigGraph) AdjacencyMap() (AdjacencyMap, error) {
	_ = "STUB: not implemented"
	return *new(AdjacencyMap), nil
}

// SubgraphObjects returns all objects in the graph reachable from the source object, including the source object.
// It uses a depth-first search to traverse the graph.
// If the source object is not in the graph, no objects are returned.
func (g *ConfigGraph) SubgraphObjects(sourceHash ObjectHash) ([]client.Object, error) {
	_ = "STUB: not implemented"
	// First, ensure the source object is in the graph.
	return nil, nil
}

// If the source object is not in the graph, return an empty list.
