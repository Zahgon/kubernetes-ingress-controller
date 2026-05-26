package helpers

import (
	"context"

	"k8s.io/client-go/kubernetes"
)

func CreateIngressClass(ctx context.Context, ingressClassName string, client *kubernetes.Clientset) error {
	_ = "STUB: not implemented"
	return nil
}

// If for some reason the ingress class is already in the cluster don't
// fail the whole test suite but recreate it and continue.
