package conditions

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// Option is a functional option for specifying conditions to match.
type Option func(condition metav1.Condition) bool

func Not(option Option) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithType returns a ConditionOption that matches conditions with the given type.
func WithType(conditionType string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithStatus returns a ConditionOption that matches conditions with the given status.
func WithStatus(status metav1.ConditionStatus) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithReason returns a ConditionOption that matches conditions with the given reason.
func WithReason(reason string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithMessage returns a ConditionOption that matches conditions with the given message.
func WithMessage(message string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithLastTransitionTime returns a ConditionOption that matches conditions with the given last transition time.
func WithLastTransitionTime(lastTransitionTime metav1.Time) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithCondition returns a ConditionOption that matches conditions with the given condition.
func WithCondition(condition metav1.Condition) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// Contain returns true if the given conditions slice contains a condition that matches all of the given options.
func Contain(conditions []metav1.Condition, options ...Option) bool {
	_ = "STUB: not implemented"
	return false
}
