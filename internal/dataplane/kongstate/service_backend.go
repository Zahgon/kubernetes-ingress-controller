package kongstate

import (
	"github.com/samber/mo"
	k8stypes "k8s.io/apimachinery/pkg/types"
)

// ServiceBackendType is the type of the backend.
type ServiceBackendType string

const (
	// ServiceBackendTypeKongServiceFacade means that the backend is an incubatorv1alpha1.KongServiceFacade.
	ServiceBackendTypeKongServiceFacade ServiceBackendType = "KongServiceFacade"

	// ServiceBackendTypeKubernetesService means that the backend is a Kubernetes Service.
	ServiceBackendTypeKubernetesService ServiceBackendType = "KubernetesService"
)

type ServiceBackends []ServiceBackend

// ServiceBackend represents a backend for a Kong Service. It can be a Kubernetes Service or a KongServiceFacade.
type ServiceBackend struct {
	backendType    ServiceBackendType
	namespacedName k8stypes.NamespacedName
	portDef        PortDef
	weight         *int
}

// NewServiceBackend creates a new ServiceBackend with an arbitrary backend type.
func NewServiceBackend(
	t ServiceBackendType,
	nn k8stypes.NamespacedName,
	portDef PortDef,
) (ServiceBackend, error) {
	_ = "STUB: not implemented"
	return *new(ServiceBackend), nil
}

// NewServiceBackendForService creates a new ServiceBackend for a Kubernetes Service.
func NewServiceBackendForService(nn k8stypes.NamespacedName, portDef PortDef) (ServiceBackend, error) {
	_ = "STUB: not implemented"
	return *new(ServiceBackend), nil
}

// NewServiceBackendForServiceFacade creates a new ServiceBackend for a KongServiceFacade.
func NewServiceBackendForServiceFacade(nn k8stypes.NamespacedName, portDef PortDef) (ServiceBackend, error) {
	_ = "STUB: not implemented"
	return *new(ServiceBackend), nil
}

// SetWeight sets the weight of the backend used for load-balancing.
func (s *ServiceBackend) SetWeight(weight int32) { _ = "STUB: not implemented"; return }

// Name returns the name of the backend resource (Service or KongServiceFacade).
func (s *ServiceBackend) Name() string { _ = "STUB: not implemented"; return "" }

// Namespace returns the namespace of the backend resource (Service or KongServiceFacade).
func (s *ServiceBackend) Namespace() string { _ = "STUB: not implemented"; return "" }

// PortDef returns the port definition of the backend.
func (s *ServiceBackend) PortDef() PortDef {
	_ = "STUB: not implemented"

	// Weight returns the weight of the backend used for load-balancing.
	return *new(PortDef)
}

func (s *ServiceBackend) Weight() mo.Option[int] { _ = "STUB: not implemented"; return nil }

// IsServiceFacade returns true if the backend is a KongServiceFacade. Otherwise, returns false
// what means that the backend is a Kubernetes Service.
func (s *ServiceBackend) IsServiceFacade() bool { _ = "STUB: not implemented"; return false }
