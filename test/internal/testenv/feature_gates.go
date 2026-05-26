package testenv

func GetFeatureGates() string {
	_ = "STUB: not implemented"
	// Due to the possibility of running tests between different versions,
	// it is necessary to adjust feature gates according to different KIC versions.
	//
	// Versions below 3.1.x cannot recognize the KongServiceFacade feature gate.
	// We only need to set `GatewayAlpha=true`.
	//
	// https://github.com/Kong/kubernetes-ingress-controller/issues/5373
	return ""
}
