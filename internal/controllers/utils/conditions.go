package utils

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/util/kubernetes/object"
)

const (
	// ProgrammedConditionTrueMessage is the message for the programmed condition when it is True.
	ProgrammedConditionTrueMessage = "Object was successfully configured in Kong."

	// ProgrammedConditionFalseInvalidMessage is the message for the programmed condition when it is False with reason Invalid.
	ProgrammedConditionFalseInvalidMessage = "Object failed to be configured in Kong - see its attached Events for more information."

	// ProgrammedConditionFalsePendingMessage is the message for the programmed condition when it is False with reason Pending.
	ProgrammedConditionFalsePendingMessage = "Object is pending configuration in Kong."
)

type ProgrammedConditionOption func(object.ConfigurationStatus, *metav1.Condition)

// WithUnknownMessage sets the message of the desired Programmed condition to the given message if the
// configuration status is Unknown.
func WithUnknownMessage(message string) ProgrammedConditionOption {
	_ = "STUB: not implemented"
	return *new(ProgrammedConditionOption)
}

// EnsureProgrammedCondition ensures that the programmed condition is present in the conditions slice with the
// status reflecting the current configuration status of the object.
// If the condition is already present with the correct status, the conditions slice is returned unmodified and false is
// returned as the second return value. If the condition is not present or has the wrong status, the conditions slice is
// returned with the condition updated and true is returned.
func EnsureProgrammedCondition(
	configurationStatus object.ConfigurationStatus,
	objectGeneration int64,
	conditions []metav1.Condition,
	options ...ProgrammedConditionOption,
) (
	updatedConditions []metav1.Condition,
	updateNeeded bool,
) {
	_ = "STUB: not implemented"
	return nil, false
}

// Do not update existing "Programmed" condition to Unknown to prevent races on updating status when new instance starts.
