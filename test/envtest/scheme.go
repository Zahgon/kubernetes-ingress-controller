package envtest

import (
	"testing"

	k8sruntime "k8s.io/apimachinery/pkg/runtime"
)

type SchemeOption func(t *testing.T, s *k8sruntime.Scheme)

// WithGatewayAPI registers the Gateway API types with the scheme.
func WithGatewayAPI(t *testing.T, s *k8sruntime.Scheme) { _ = "STUB: not implemented"; return }

// WithKong registers the Kong types with the scheme.
func WithKong(t *testing.T, s *k8sruntime.Scheme) { _ = "STUB: not implemented"; return }

// Scheme returns a new scheme with the default Kubernetes types registered.
// It accepts optional SchemeOptions to register additional types.
func Scheme(t *testing.T, opts ...SchemeOption) *k8sruntime.Scheme {
	_ = "STUB: not implemented"
	return nil
}
