package builder

import (
	netv1 "k8s.io/api/networking/v1"
)

type IngressBuilder struct {
	ingress netv1.Ingress
}

// NewIngress builds an Ingress object with the given name and class, when "" is passed as class parameter
// the field .Spec.IngressClassName is not set.
func NewIngress(name string, class string) *IngressBuilder { _ = "STUB: not implemented"; return nil }

func (b *IngressBuilder) Build() *netv1.Ingress { _ = "STUB: not implemented"; return nil }

func (b *IngressBuilder) WithLegacyClassAnnotation(class string) *IngressBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *IngressBuilder) WithRules(rules ...netv1.IngressRule) *IngressBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *IngressBuilder) WithNamespace(namespace string) *IngressBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *IngressBuilder) WithAnnotations(annotations map[string]string) *IngressBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *IngressBuilder) WithKongPlugins(names ...string) *IngressBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (b *IngressBuilder) WithDefaultBackend(backend *netv1.IngressBackend) *IngressBuilder {
	_ = "STUB: not implemented"
	return nil
}
