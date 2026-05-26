package mocks

import (
	"context"
	"sync"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/clients"
)

// ConfigStatusNotifier is a mock implementation of clients.ConfigStatusNotifier.
type ConfigStatusNotifier struct {
	lastGatewayConfigStatus     clients.GatewayConfigApplyStatus
	receivedKonnectConfigStatus []clients.KonnectConfigUploadStatus
	lock                        sync.RWMutex
}

func (c *ConfigStatusNotifier) NotifyGatewayConfigStatus(_ context.Context, status clients.GatewayConfigApplyStatus) {
	_ = "STUB: not implemented"
	return
}

func (c *ConfigStatusNotifier) NotifyKonnectConfigStatus(_ context.Context, status clients.KonnectConfigUploadStatus) {
	_ = "STUB: not implemented"
	return
}

func (c *ConfigStatusNotifier) LastGatewayConfigStatus() clients.GatewayConfigApplyStatus {
	_ = "STUB: not implemented"
	return *new(clients.GatewayConfigApplyStatus)
}

func (c *ConfigStatusNotifier) FirstKonnectConfigStatus() (clients.KonnectConfigUploadStatus, bool) {
	_ = "STUB: not implemented"
	return *new(clients.KonnectConfigUploadStatus), false
}
