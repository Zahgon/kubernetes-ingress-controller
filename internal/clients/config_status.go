package clients

import (
	"context"

	"github.com/go-logr/logr"
)

// ConfigStatus is an enumerated type that represents the status of the configuration synchronisation.
// Look at CalculateConfigStatus for more details.
type ConfigStatus string

const (
	ConfigStatusOK                                         ConfigStatus = "OK"
	ConfigStatusTranslationErrorHappened                   ConfigStatus = "TranslationErrorHappened"
	ConfigStatusApplyFailed                                ConfigStatus = "ApplyFailed"
	ConfigStatusOKKonnectApplyFailed                       ConfigStatus = "OKKonnectApplyFailed"
	ConfigStatusTranslationErrorHappenedKonnectApplyFailed ConfigStatus = "TranslationErrorHappenedKonnectApplyFailed"
	ConfigStatusApplyFailedKonnectApplyFailed              ConfigStatus = "ApplyFailedKonnectApplyFailed"
	ConfigStatusUnknown                                    ConfigStatus = "Unknown"
)

// GatewayConfigApplyStatus stores the status of building Kong configuration and sending configuration to Kong gateways.
type GatewayConfigApplyStatus struct {
	// TranslationFailuresOccurred is true means Translation of some of Kubernetes objects failed.
	TranslationFailuresOccurred bool

	// Any error occurred when syncing with Gateways.
	ApplyConfigFailed bool
}

// KonnectConfigUploadStatus stores the status of uploading configuration to Konnect.
type KonnectConfigUploadStatus struct {
	// Failed indicates whether the config upload to Konnect failed.
	Failed bool
}

// CalculateConfigStatus calculates a clients.ConfigStatus that sums up the configuration synchronisation result as
// a single enumerated value.
func CalculateConfigStatus(g GatewayConfigApplyStatus, k KonnectConfigUploadStatus) ConfigStatus {
	_ = "STUB: not implemented"
	return *new(ConfigStatus)
}

// We don't care about translation failures if we can't apply to gateways.

// We don't care about translation failures if we can't apply to gateways.

// Shouldn't happen.

type ConfigStatusNotifier interface {
	NotifyGatewayConfigStatus(context.Context, GatewayConfigApplyStatus)
	NotifyKonnectConfigStatus(context.Context, KonnectConfigUploadStatus)
}

type ConfigStatusSubscriber interface {
	SubscribeGatewayConfigStatus() chan GatewayConfigApplyStatus
	SubscribeKonnectConfigStatus() chan KonnectConfigUploadStatus
}

type NoOpConfigStatusNotifier struct{}

var _ ConfigStatusNotifier = NoOpConfigStatusNotifier{}

func (n NoOpConfigStatusNotifier) NotifyGatewayConfigStatus(_ context.Context, _ GatewayConfigApplyStatus) {
	_ = "STUB: not implemented"
	return
}

func (n NoOpConfigStatusNotifier) NotifyKonnectConfigStatus(_ context.Context, _ KonnectConfigUploadStatus) {
	_ = "STUB: not implemented"
	return
}

type ChannelConfigNotifier struct {
	gatewayStatusCh chan GatewayConfigApplyStatus
	konnectStatusCh chan KonnectConfigUploadStatus
	logger          logr.Logger
}

var _ ConfigStatusNotifier = &ChannelConfigNotifier{}

func NewChannelConfigNotifier(logger logr.Logger) *ChannelConfigNotifier {
	_ = "STUB: not implemented"
	return nil
}

// NotifyGatewayConfigStatus notifies status of sending configuration to Kong gateway(s).
func (n *ChannelConfigNotifier) NotifyGatewayConfigStatus(ctx context.Context, status GatewayConfigApplyStatus) {
	_ = "STUB: not implemented"
	return
}

// NotifyKonnectConfigStatus notifies status of sending configuration to Konnect.
func (n *ChannelConfigNotifier) NotifyKonnectConfigStatus(ctx context.Context, status KonnectConfigUploadStatus) {
	_ = "STUB: not implemented"
	return
}

func (n *ChannelConfigNotifier) SubscribeGatewayConfigStatus() chan GatewayConfigApplyStatus {
	_ = "STUB: not implemented"
	// TODO: in case of multiple subscribers, we should use a fan-out pattern.
	return nil
}

func (n *ChannelConfigNotifier) SubscribeKonnectConfigStatus() chan KonnectConfigUploadStatus {
	_ = "STUB: not implemented"
	// TODO: in case of multiple subscribers, we should use a fan-out pattern.
	return nil
}
