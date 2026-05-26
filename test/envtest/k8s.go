package envtest

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

// CreateNamespace creates namespace using the provided client and returns it.
func CreateNamespace(ctx context.Context, t *testing.T, client ctrlclient.Client) corev1.Namespace {
	_ = "STUB: not implemented"
	return *new(corev1.Namespace)
}

// No need to remove the namespace since envtest cannot delete namespaces:
// https://book.kubebuilder.io/reference/envtest.html#namespace-usage-limitation

// CreatePod creates pod using the provided client and returns it.
func CreatePod(ctx context.Context, t *testing.T, client ctrlclient.Client, ns string) corev1.Pod {
	_ = "STUB: not implemented"
	return *new(corev1.Pod)
}
