package mocks

import (
	"sync"

	"k8s.io/apimachinery/pkg/runtime"
)

// EventRecorder is a mock implementation of the k8s.io/client-go/tools/record.EventRecorder interface.
type EventRecorder struct {
	events []string
	l      sync.RWMutex
}

func NewEventRecorder() *EventRecorder { _ = "STUB: not implemented"; return nil }

func (r *EventRecorder) Event(o runtime.Object, eventtype, reason, message string) {
	_ = "STUB: not implemented"
	return
}

func (r *EventRecorder) Eventf(o runtime.Object, eventtype, reason, messageFmt string, args ...any) {
	_ = "STUB: not implemented"
	return
}

func (r *EventRecorder) AnnotatedEventf(o runtime.Object, _ map[string]string, eventtype, reason, messageFmt string, args ...any) {
	_ = "STUB: not implemented"
	return
}

func (r *EventRecorder) Events() []string { _ = "STUB: not implemented"; return nil }

func (r *EventRecorder) writeEvent(o runtime.Object, eventtype, reason, messageFmt string, args ...any) {
	_ = "STUB: not implemented"
	return
}
