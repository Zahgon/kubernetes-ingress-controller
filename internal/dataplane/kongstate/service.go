package kongstate

import (
	"github.com/kong/go-kong/kong"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Services is a list of kongstate.Service objects with sorting enabled based
// on a lexographical comparison of the underlying kong.Service names which are
// always expected to be unique.
type Services []*Service

func (s Services) Len() int { _ = "STUB: not implemented"; return 0 }

func (s Services) Swap(i, j int) { _ = "STUB: not implemented"; return }

func (s Services) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

// Service represents a service in Kong and holds routes associated with the
// service and other k8s metadata.
type Service struct {
	kong.Service
	Namespace string
	Routes    []Route
	Plugins   []kong.Plugin

	Backends    []ServiceBackend
	K8sServices map[string]*corev1.Service

	// Parent is the parent object of this Service.
	// It is expected to be a Kubernetes object which translation resulted in creating this Kong Service.
	// For example, if this Service was created as a result of translating a Kubernetes Ingress, then
	// Parent is expected to be the Ingress object itself.
	Parent client.Object
}

func (s *Service) overridePath(anns map[string]string) { _ = "STUB: not implemented"; return }

// kong errors if path doesn't start with `/`

func (s *Service) overrideProtocol(anns map[string]string) { _ = "STUB: not implemented"; return }

func (s *Service) overrideConnectTimeout(anns map[string]string) { _ = "STUB: not implemented"; return }

func (s *Service) overrideWriteTimeout(anns map[string]string) { _ = "STUB: not implemented"; return }

func (s *Service) overrideReadTimeout(anns map[string]string) { _ = "STUB: not implemented"; return }

func (s *Service) overrideRetries(anns map[string]string) { _ = "STUB: not implemented"; return }

func (s *Service) overrideTLSVerify(anns map[string]string) { _ = "STUB: not implemented"; return }

func (s *Service) overrideTLSVerifyDepth(anns map[string]string) { _ = "STUB: not implemented"; return }

// overrideByAnnotation modifies the Kong service based on annotations
// on the Kubernetes service.
func (s *Service) overrideByAnnotation(anns map[string]string) { _ = "STUB: not implemented"; return }

// override sets Service fields using Kubernetes Service annotations.
func (s *Service) override() error { _ = "STUB: not implemented"; return nil }

// Apply overrides from Kubernetes Service annotations. As we keep them in a map, let's first sort its keys to ensure
// deterministic order of overrides.

// grpc(s) doesn't accept a path
