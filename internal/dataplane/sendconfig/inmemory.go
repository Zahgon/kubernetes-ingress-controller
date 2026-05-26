package sendconfig

import (
	"context"
	"io"

	"github.com/go-logr/logr"
	"github.com/kong/go-database-reconciler/pkg/file"
	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/metrics"
)

type ConfigService interface {
	ReloadDeclarativeRawConfig(
		ctx context.Context,
		config io.Reader,
		checkHash bool,
		flattenErrors bool,
	) error
}

type ContentToDBLessConfigConverter interface {
	// Convert converts a decK's file.Content to a DBLessConfig.
	// Implementations are allowed to modify the input *file.Content. Make sure it's copied beforehand if needed.
	Convert(content *file.Content) DBLessConfig
}

// UpdateStrategyInMemory implements the UpdateStrategy interface. It updates Kong's data-plane
// configuration using its `POST /config` endpoint that is used by ConfigService.ReloadDeclarativeRawConfig.
type UpdateStrategyInMemory struct {
	configService   ConfigService
	configConverter ContentToDBLessConfigConverter
	logger          logr.Logger
}

func NewUpdateStrategyInMemory(
	configService ConfigService,
	configConverter ContentToDBLessConfigConverter,
	logger logr.Logger,
) UpdateStrategyInMemory {
	_ = "STUB: not implemented"
	return *new(UpdateStrategyInMemory)
}

func (s UpdateStrategyInMemory) Update(ctx context.Context, targetState ContentWithHash) (mo.Option[int], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If the returned error is an APIError with a 400 status code, we can try to parse the response body to get the
// resource errors and produce an UpdateError with them.

// ...otherwise, we return the original one.

func (s UpdateStrategyInMemory) MetricsProtocol() metrics.Protocol {
	_ = "STUB: not implemented"
	return *new(metrics.Protocol)
}

func (s UpdateStrategyInMemory) Type() string { _ = "STUB: not implemented"; return "" }

type InMemoryClient interface {
	BaseRootURL() string
	ReloadDeclarativeRawConfig(ctx context.Context, config io.Reader, checkHash bool, flattenErrors bool) ([]byte, error)
}
