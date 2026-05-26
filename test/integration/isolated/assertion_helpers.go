package isolated

import (
	"testing"
)

func assertEventuallyNoResponseUDP(t *testing.T, udpGatewayURL string) {
	_ = "STUB: not implemented"
	return
}

// For UDP lack of response (a timeout) means that we can't reach a service.

func assertEventuallyResponseUDP(t *testing.T, udpGatewayURL, expectedMsg string) {
	_ = "STUB: not implemented"
	return
}

func assertEventuallyNoResponseTCP(t *testing.T, tcpGatewayURL string) {
	_ = "STUB: not implemented"
	return
}

func assertEventuallyResponseTCP(t *testing.T, tcpGatewayURL, expectedMsg string) {
	_ = "STUB: not implemented"
	return
}
