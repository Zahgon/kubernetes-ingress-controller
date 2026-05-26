package sendconfig

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/metrics"
)

type UpdateSkippedDueToBackoffStrategyError struct {
	explanation string
}

func NewUpdateSkippedDueToBackoffStrategyError(explanation string) UpdateSkippedDueToBackoffStrategyError {
	_ = "STUB: not implemented"
	return *new(UpdateSkippedDueToBackoffStrategyError)
}

func (e UpdateSkippedDueToBackoffStrategyError) Error() string {
	_ = "STUB: not implemented"
	return ""
}

// UpdateStrategyWithBackoff decorates any UpdateStrategy to respect a passed adminapi.UpdateBackoffStrategy.
type UpdateStrategyWithBackoff struct {
	decorated       UpdateStrategy
	backoffStrategy adminapi.UpdateBackoffStrategy
	logger          logr.Logger
}

func NewUpdateStrategyWithBackoff(
	decorated UpdateStrategy,
	backoffStrategy adminapi.UpdateBackoffStrategy,
	logger logr.Logger,
) UpdateStrategyWithBackoff {
	_ = "STUB: not implemented"
	return *new(UpdateStrategyWithBackoff)
}

// Update will ensure that the decorated UpdateStrategy.Update is called only when an underlying
// UpdateBackoffStrategy.CanUpdate is satisfied.
// In case it's not, it will return a predefined ErrUpdateSkippedDueToBackoffStrategy.
// In case it is, apart from calling UpdateStrategy.Update, it will also register a success or a failure of an update
// attempt so that the UpdateBackoffStrategy can keep track of it.
// When the update is successful, it returns the number of bytes sent to the DataPlane or mo.None when
// it's impossible to determine the number of bytes sent e.g. for dbmode (deck) strategy.
func (s UpdateStrategyWithBackoff) Update(ctx context.Context, targetContent ContentWithHash) (n mo.Option[int], err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s UpdateStrategyWithBackoff) MetricsProtocol() metrics.Protocol {
	_ = "STUB: not implemented"
	return *new(metrics.Protocol)
}

func (s UpdateStrategyWithBackoff) Type() string { _ = "STUB: not implemented"; return "" }
