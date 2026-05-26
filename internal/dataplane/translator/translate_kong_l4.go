package translator

import (
	netv1 "k8s.io/api/networking/v1"

	configurationv1beta1 "github.com/kong/kubernetes-configuration/v2/api/configuration/v1beta1"
)

func (t *Translator) ingressRulesFromTCPIngressV1beta1() ingressRules {
	_ = "STUB: not implemented"
	return *new(ingressRules)
}

func (t *Translator) ingressRulesFromUDPIngressV1beta1() ingressRules {
	_ = "STUB: not implemented"
	return *new(ingressRules)
}

// generate the kong Route based on the listen port

// generate the kong Service backend for the UDPIngress rules

func tcpIngressToNetworkingTLS(tls []configurationv1beta1.IngressTLS) []netv1.IngressTLS {
	_ = "STUB: not implemented"
	return nil
}
