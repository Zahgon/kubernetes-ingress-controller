package utils

import (
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

const defaultIngressClassAnnotation = "ingressclass.kubernetes.io/is-default-class"

// IsDefaultIngressClass returns whether an IngressClass is the default IngressClass.
func IsDefaultIngressClass(obj client.Object) bool { _ = "STUB: not implemented"; return false }

// MatchesIngressClass indicates whether or not an object belongs to a given ingress class.
func MatchesIngressClass(obj client.Object, controllerIngressClass string, isDefault bool) bool {
	_ = "STUB: not implemented"
	return false
}

// For KongCustomEntities, we check whether the `spec.ControllerName` matches.

// GeneratePredicateFuncsForIngressClassFilter builds a controller-runtime reconciliation predicate function which filters out objects
// which have their ingress class set to the a value other than the controller class.
func GeneratePredicateFuncsForIngressClassFilter(name string) predicate.Funcs {
	_ = "STUB: not implemented"
	return *new(predicate.Funcs)
}

// we assume true for isDefault here because the predicates have no client and cannot check if the class is
// default. classless and are filtered out by Reconcile() if the configured class is not the default class

// IsIngressClassEmpty returns true if an object has no ingress class information or false otherwise.
func IsIngressClassEmpty(obj client.Object) bool { _ = "STUB: not implemented"; return false }

// netv1.Ingress is the only kind with an explicit IngressClassName field. All other resources use annotations
// the annotation is deprecated for netv1.Ingress, and the older Ingress versions are themselves deprecated
// our CRDs use the annotation, but should probably transition to a field eventually to align with Ingress

// CRDExists returns false if CRD does not exist.
func CRDExists(restMapper meta.RESTMapper, gvr schema.GroupVersionResource) bool {
	_ = "STUB: not implemented"
	return false
}
