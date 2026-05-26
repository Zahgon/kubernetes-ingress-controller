package util

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// K8sObjectInfo describes a Kubernetes object.
type K8sObjectInfo struct {
	Name             string
	Namespace        string
	Annotations      map[string]string
	GroupVersionKind schema.GroupVersionKind
}

func (k K8sObjectInfo) GetAnnotations() map[string]string { _ = "STUB: not implemented"; return nil }

func (k K8sObjectInfo) GetNamespace() string {
	_ = "STUB: not implemented"

	// FromK8sObject extracts information from a Kubernetes object.
	// It performs a shallow copy of object annotations so any modifications after
	// calling FromK8sObject will have an effect on the original object.
	return ""
}

func FromK8sObject(obj client.Object) K8sObjectInfo {
	_ = "STUB: not implemented"
	return *new(K8sObjectInfo)
}

// We return a copy of annotations map here because translator functions may modify annotations
// and that change would then be stored in store which is not desired.

// TypeMetaFromGVK returns typemeta from groupversionkind of a k8s object.
func TypeMetaFromGVK(gvk schema.GroupVersionKind) metav1.TypeMeta {
	_ = "STUB: not implemented"
	return *new(metav1.TypeMeta)
}
