package subtranslator

import (
	netv1 "k8s.io/api/networking/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/kongstate"
)

func PortDefFromServiceBackendPort(sbp *netv1.ServiceBackendPort) kongstate.PortDef {
	_ = "STUB: not implemented"
	return *new(kongstate.PortDef)
}

func PortDefFromPortNumber(port int32) kongstate.PortDef {
	_ = "STUB: not implemented"
	return *new(kongstate.PortDef)
}
