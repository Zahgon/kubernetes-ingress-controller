package builder

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

func NewAllowedRoutesFromSameNamespaces() *gatewayapi.AllowedRoutes {
	_ = "STUB: not implemented"
	return nil
}

func NewAllowedRoutesFromAllNamespaces() *gatewayapi.AllowedRoutes {
	_ = "STUB: not implemented"
	return nil
}

func NewAllowedRoutesFromSelectorNamespace(selector *metav1.LabelSelector) *gatewayapi.AllowedRoutes {
	_ = "STUB: not implemented"
	return nil
}
