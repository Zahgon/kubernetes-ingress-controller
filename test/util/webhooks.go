package util

// This hack is tracked in https://github.com/Kong/kubernetes-ingress-controller/issues/1613:
//
// The test process (`go test github.com/Kong/kubernetes-ingress-controller/test/integration/...`) serves the webhook
// endpoints to be consumed by the apiserver (so that the tests can apply a ValidatingWebhookConfiguration and test
// those validations).
//
// In order to make that possible, we needed to allow the apiserver (that gets spun up by the test harness) to access
// the system under test (which runs as a part of the `go test` process).
// Below, we're making an audacious assumption that the host running the `go test` process is either:
//
// - a direct Docker host on the default bridge, and that the apiserver is running within a context
// (such as KIND running on that same docker bridge), from which 172.17.0.1 routes to the host OR
// - a Colima host, and that the apiserver is running within a docker container hosted by Colima
// from which 192.168.5.2 routes to the host (https://github.com/abiosoft/colima/issues/220)
//
// This works if the test runs against a KIND cluster, and does not work against cloud providers (like GKE).

const AdmissionWebhookListenPort = 49023

// GetAdmissionWebhookListenHost returns the host IP address depends on environment where the test is running.
func GetAdmissionWebhookListenHost() string { _ = "STUB: not implemented"; return "" }

var admissionWebhookListenHost = getHostIPbyType(getHostType())

type hostType string

const (
	hostTypeColima hostType = "colima"
	hostTypeLima   hostType = "lima"
	defaultDocker  hostType = "defaultDocker"
)

func getHostIPbyType(ht hostType) string {
	_ = "STUB: not implemented"
	// Read more about those IPs in the docs of particular solution, e.g. for Lima:
	// https://github.com/lima-vm/socket_vmnet?tab=readme-ov-file#how-to-use-static-ip-addresses
	return ""
}

func getHostType() hostType { _ = "STUB: not implemented"; return *new(hostType) }
