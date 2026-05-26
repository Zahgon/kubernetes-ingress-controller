package manager

import (
	"context"

	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// TypeMetaSettingClient decorates client.Client so that it populates the TypeMeta field of the
// object after fetching it from the API server.
type TypeMetaSettingClient struct {
	client.Client
}

func NewTypeMetaSettingClient(c client.Client) TypeMetaSettingClient {
	_ = "STUB: not implemented"
	return *new(TypeMetaSettingClient)
}

// Get retrieves an object from the Kubernetes API server and populates the TypeMeta field of the object.
func (c TypeMetaSettingClient) Get(
	ctx context.Context,
	key client.ObjectKey,
	obj client.Object,
	opts ...client.GetOption,
) error {
	_ = "STUB: not implemented"
	return nil
}

// newManagerClient generates a controller-runtime client and wraps it in our override decorator.
func newManagerClient(config *rest.Config, options client.Options) (client.Client, error) {
	_ = "STUB: not implemented"
	return *new(client.Client), nil
}
