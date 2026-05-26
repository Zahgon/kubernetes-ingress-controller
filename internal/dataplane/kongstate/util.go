package kongstate

import (
	"github.com/kong/go-kong/kong"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configurationv1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

func getKongIngressForServices(
	s store.Storer,
	services []*corev1.Service,
) (*configurationv1.KongIngress, error) {
	_ = "STUB: not implemented"
	// loop through each service and retrieve the attached KongIngress resources.
	// there can only be one KongIngress for a group of services: either one of
	// them is configured with a KongIngress and this configures the Kong Service
	// or Upstream OR all of them can be configured but they must be configured
	// with the same KongIngress.
	return nil, nil
}

// check if the service is even configured with a KongIngress

// some other service in the group may yet have a KongIngress attachment

// retrieve the attached KongIngress for the service

// we found the KongIngress for these services. We don't have to check any
// further services as validation is expected to ensure all these Services
// already are annotated with the exact same overrides.

// there are no KongIngress resources for these services.

func getKongIngressFromObjectMeta(
	s store.Storer,
	obj client.Object,
) (
	*configurationv1.KongIngress, error,
) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getKongIngressFromObjAnnotations(
	s store.Storer,
	obj client.Object,
) (
	*configurationv1.KongIngress, error,
) {
	_ = "STUB: not implemented"
	return nil, nil
}

// prettyPrintServiceList makes a clean printable list of Kubernetes
// services for the purpose of logging (errors, info, etc.).
func prettyPrintServiceList(services []*corev1.Service) string {
	_ = "STUB: not implemented"
	return ""
}

// RawConfigToConfiguration decodes raw JSON to the format of Kong configuration.
// it is run after all patches applied to the initial config.
func RawConfigToConfiguration(raw []byte) (kong.Configuration, error) {
	_ = "STUB: not implemented"
	return *new(kong.Configuration), nil
}
