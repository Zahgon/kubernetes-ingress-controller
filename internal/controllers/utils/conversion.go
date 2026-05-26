package utils

import (
	corev1 "k8s.io/api/core/v1"
	netv1 "k8s.io/api/networking/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// UpdateLoadBalancerIngress updates any supported Ingress object with new []netv1.IngressLoadBalancerIngress
// in a backward-compatible fashion if needed. Update does not happen in case there are no changes detected.
func UpdateLoadBalancerIngress(
	ingress client.Object,
	newAddresses []netv1.IngressLoadBalancerIngress,
) (updateNeeded bool, err error) {
	_ = "STUB: not implemented"
	// Convert to netv1 so that we can compare it with newAddresses.
	return false, nil
}

func netV1ToCoreV1LoadBalancerIngress(in []netv1.IngressLoadBalancerIngress) []corev1.LoadBalancerIngress {
	_ = "STUB: not implemented"
	return nil
}

// consciously omitting ports as we do not populate them

func ingressToNetV1LoadBalancerIngressStatus(in any) ([]netv1.IngressLoadBalancerIngress, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func coreV1ToNetV1LoadBalancerIngress(in []corev1.LoadBalancerIngress) []netv1.IngressLoadBalancerIngress {
	_ = "STUB: not implemented"
	return nil
}

// consciously omitting ports as we do not populate them
