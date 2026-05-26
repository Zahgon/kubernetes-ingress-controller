package translator

import "sigs.k8s.io/controller-runtime/pkg/client"

// ObjectsCollector collects objects for later use.
// Its methods are safe to call with a nil receiver.
type ObjectsCollector struct {
	objects []client.Object
}

func NewObjectsCollector() *ObjectsCollector { _ = "STUB: not implemented"; return nil }

// Add adds an object to the collector. Noop if the receiver is nil.
func (p *ObjectsCollector) Add(obj client.Object) { _ = "STUB: not implemented"; return }

// Pop returns the objects collected so far and resets the collector.
// Returns nil if the receiver is nil.
func (p *ObjectsCollector) Pop() []client.Object { _ = "STUB: not implemented"; return nil }
