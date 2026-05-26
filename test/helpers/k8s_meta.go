package helpers

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
)

// WithTypeMeta adds type meta to the given object based on its Go type.
func WithTypeMeta[T runtime.Object](t *testing.T, obj T) T {
	_ = "STUB: not implemented"
	return *new(T)
}
