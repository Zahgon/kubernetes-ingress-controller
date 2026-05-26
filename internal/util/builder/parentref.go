package builder

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// ParentReferenceBuilder is a builder for constructing gatewayapi.ParentReference objects.
// Primarily used for testing.
type ParentReferenceBuilder struct {
	pr gatewayapi.ParentReference
}

// NewParentReference creates a new instance of ParentReferenceBuilder.
func NewParentReference() *ParentReferenceBuilder { _ = "STUB: not implemented"; return nil }

// Group sets the Group field of the ParentReference.
func (b *ParentReferenceBuilder) Group(group gatewayapi.Group) *ParentReferenceBuilder {
	_ = "STUB: not implemented"
	return nil
}

// Kind sets the Kind field of the ParentReference.
func (b *ParentReferenceBuilder) Kind(kind gatewayapi.Kind) *ParentReferenceBuilder {
	_ = "STUB: not implemented"
	return nil
}

// Namespace sets the Namespace field of the ParentReference.
func (b *ParentReferenceBuilder) Namespace(namespace gatewayapi.Namespace) *ParentReferenceBuilder {
	_ = "STUB: not implemented"
	return nil
}

// Name sets the Name field of the ParentReference.
func (b *ParentReferenceBuilder) Name(name gatewayapi.ObjectName) *ParentReferenceBuilder {
	_ = "STUB: not implemented"
	return nil

	// SectionName sets the SectionName field of the ParentReference.
}

func (b *ParentReferenceBuilder) SectionName(sectionName gatewayapi.SectionName) *ParentReferenceBuilder {
	_ = "STUB: not implemented"
	return nil
}

// Build returns the configured ParentReference.
func (b *ParentReferenceBuilder) Build() gatewayapi.ParentReference {
	_ = "STUB: not implemented"
	return *new(gatewayapi.ParentReference)
}
