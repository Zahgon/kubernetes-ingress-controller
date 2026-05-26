package k8s

import (
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// GetKubeconfig returns a Kubernetes REST config object based on the configuration.
func GetKubeconfig(c managercfg.Config) (*rest.Config, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If no kubeconfig path or REST config is provided, use the in-cluster config.

// If a REST config is provided, use it directly.

// Set the user agent so it's possible to identify the controller in the API server logs.

// Configure K8s client rate-limiting.

// GetKubeClient returns a Kubernetes client based on the configuration.
func GetKubeClient(c managercfg.Config) (client.Client, error) {
	_ = "STUB: not implemented"
	return *new(client.Client), nil
}
