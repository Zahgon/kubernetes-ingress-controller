package gatewayapi

import (
	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// RefChecker is a wrapper type that facilitates checking whether a backendRef is allowed
// by a referenceGrantTo set.
type RefChecker[T BackendRefT] struct {
	target     client.Object
	backendRef T
	log        logr.Logger
}

// NewRefCheckerForRoute returns a RefChecker for the provided route and backendRef.
func NewRefCheckerForRoute[T BackendRefT](log logr.Logger, route client.Object, ref T) RefChecker[T] {
	_ = "STUB: not implemented"
	return nil
}

func NewRefCheckerForKongPlugin[T BackendRefT](log logr.Logger, target client.Object, requester T) RefChecker[T] {
	_ = "STUB: not implemented"
	return nil
}

// TODO https://github.com/Kong/kubernetes-ingress-controller/issues/6000 this has separate cases for different types,
// but doesn't do anything meaningfully different for them (it only fills in some default info that should be available
// from the involved objects' methods). We want a generic utility that handles relationship checks for any
// client.Object. Any behavior particular to specific combinations of GVK->GVK relationships should be handled in the
// code that implements those relationships.

// IsRefAllowedByGrant is a wrapper on top of isRefAllowedByGrant checks if backendRef (that RefChecker
// holds) is permitted by the provided namespace-indexed ReferenceGrantTo set: allowedRefs.
// allowedRefs is assumed to contain Tos that only match the backendRef's parent's From, as returned by
// GetPermittedForReferenceGrantFrom.
func (rc RefChecker[T]) IsRefAllowedByGrant(
	allowedRefs map[Namespace][]ReferenceGrantTo,
) bool {
	_ = "STUB: not implemented"
	return false
}

// NOTE https://github.com/Kong/kubernetes-ingress-controller/issues/6000
// This is a catch-all that the plugins technically won't need as-is because they have their own
// inherent namespace check: if no namespace specified the ref is assumed allowed because it must be local.

// If the namespace is specified but is the same as the route's namespace, then the ref is allowed.

// TODO https://github.com/Kong/kubernetes-ingress-controller/issues/6000
// TODO These magic strings should become unnecessary once we work with client.Object

// TODO this is somewhat like the desired end state of issue #6000, but isn't viable at the moment because we
// don't actually have the From object here, we have the reference that describes it. the assertion here always
// fails because we've already extracted a type string into "br" from the reference. were we constructing an
// object from the reference that'd work, but refactoring that without a bunch of cases to build the object
// isn't obvious.

// default:
//	if obj, ok := br.(client.Object); ok {
//		if obj.GetNamespace() == "" {
//			return true
//		}
//		rc.log.V(logging.TraceLevel).Info(fmt.Sprintf("checking reference from client.Object (actual type %t", br))

//		return isRefAllowedByGrant(
//			rc.log,
//			lo.ToPtr(obj.GetNamespace()),
//			obj.GetName(),
//			obj.GetObjectKind().GroupVersionKind().Group,
//			obj.GetObjectKind().GroupVersionKind().Kind,
//			allowedRefs,
//		)
//	} else {
//		rc.log.V(logging.TraceLevel).Info(fmt.Sprintf("could not check reference for non-client.Object (actual type %t)", br))
//	}

// TODO https://github.com/Kong/kubernetes-ingress-controller/issues/6000
// this does not indicate the relationship between the NN+GK args and the allowed arg, which makes it rather
// difficult to understand

// isRefAllowedByGrant checks if backendRef is permitted by the provided namespace-indexed ReferenceGrantTo set: allowed.
// allowed is assumed to contain Tos that only match the backendRef's parent's From, as returned by
// GetPermittedForReferenceGrantFrom.
func isRefAllowedByGrant(
	log logr.Logger,
	namespace *string,
	name string,
	group string,
	kind string,
	allowed map[Namespace][]ReferenceGrantTo,
) bool {
	_ = "STUB: not implemented"
	return false

	// local references are always fine
}

// if no referent name specified, matching group/kind is sufficient

// GetPermittedForReferenceGrantFrom takes a ReferenceGrant From (a namespace, group, and kind) and returns a map
// from a namespace to a slice of ReferenceGrant Tos. When a To is included in the slice, the key namespace has a
// ReferenceGrant with those Tos and the input From.
func GetPermittedForReferenceGrantFrom(
	log logr.Logger,
	from ReferenceGrantFrom,
	grants []*ReferenceGrant,
) map[Namespace][]ReferenceGrantTo {
	_ = "STUB: not implemented"
	return nil
}

// loop over all From values in all grants. if we find a match, add all Tos to the list of Tos allowed for the
// grant namespace. this technically could add duplicate copies of the Tos if there are duplicate Froms (it makes
// no sense to add them, but it's allowed), but duplicate Tos are harmless (we only care about having at least one
// matching To when checking if a ReferenceGrant allows a reference)
