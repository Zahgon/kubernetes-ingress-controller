package manager

import (
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
)

// newEventRecorderForInstance creates a new event recorder that will annotate all events with the given instance ID.
// It implements standard the record.EventRecorder interface.
func newEventRecorderForInstance(instanceID InstanceID, eventRecorder record.EventRecorder) *eventRecorderWithID {
	_ = "STUB: not implemented"
	return nil
}

var _ record.EventRecorder = &eventRecorderWithID{}

type eventRecorderWithID struct {
	idAnnotation  map[string]string
	eventRecorder record.EventRecorder
}

func (e *eventRecorderWithID) AnnotatedEventf(
	object runtime.Object, annotations map[string]string, eventtype string, reason string, messageFmt string, args ...any,
) {
	_ = "STUB: not implemented"
	return
}

func (e *eventRecorderWithID) Event(object runtime.Object, eventtype string, reason string, message string) {
	_ = "STUB: not implemented"
	return
}

func (e *eventRecorderWithID) Eventf(object runtime.Object, eventtype string, reason string, messageFmt string, args ...any) {
	_ = "STUB: not implemented"
	return
}
