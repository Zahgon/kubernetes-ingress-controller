package utils

import (
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	commonv1alpha1 "github.com/kong/kubernetes-configuration/v2/api/common/v1alpha1"
)

// ObjectWithControlPlaneRef is an interface that represents an object that has a control plane reference.
type ObjectWithControlPlaneRef interface {
	GetControlPlaneRef() *commonv1alpha1.ControlPlaneRef
}

// GenerateCPReferenceMatchesPredicate generates a predicate function that filters out objects that have a control plane
// reference set to a value other than 'kic'.
func GenerateCPReferenceMatchesPredicate[T ObjectWithControlPlaneRef]() predicate.Predicate {
	_ = "STUB: not implemented"
	return *new(predicate.Predicate)
}

// If the cpRef is set, reconcile the object only if it is set explicitly to 'kic'.

// If there's no cpRef set, we should reconcile it as by default it's 'kic'.
