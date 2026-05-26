package telemetry

import (
	"context"
	"time"

	"k8s.io/client-go/rest"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/adminapi"
	"github.com/kong/kubernetes-ingress-controller/v3/pkg/telemetry/types"
)

// GatewayClientsProvider is an interface that provides clients for the currently discovered Gateway instances.
type GatewayClientsProvider interface {
	GatewayClients() []*adminapi.Client
	GatewayClientsCount() int
}

const (
	splunkEndpoint                   = "kong-hf.konghq.com:61833"
	splunkEndpointInsecureSkipVerify = false
	telemetryPeriod                  = time.Hour
)

type ReportConfig struct {
	SplunkEndpoint                   string
	SplunkEndpointInsecureSkipVerify bool
	TelemetryPeriod                  time.Duration
	ReportValues                     ReportValues
}

// SetupAnonymousReports sets up and starts the anonymous reporting and returns
// a cleanup function and an error.
// In case of no error returned - the caller is responsible to call the returned
// function - to stop the reports sending.
func SetupAnonymousReports(
	ctx context.Context,
	kubeCfg *rest.Config,
	clientsProvider GatewayClientsProvider,
	reportCfg ReportConfig,
	instanceID interface{ String() string },
	fixedPayloadCustomizer types.PayloadCustomizer,
) (func(), error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if anonymous reports are enabled this helps provide Kong with insights about usage of the ingress controller
// which is non-sensitive and predominantly informs us of the controller and cluster versions in use.
// This data helps inform us what versions, features, e.t.c. end-users are actively using which helps to inform
// our prioritization of work and we appreciate when our end-users provide them, however if you do feel
// uncomfortable and would rather turn them off run the controller with the "--anonymous-reports false" flag.

// This now only uses the first instance for telemetry reporting.
// That's fine because we allow for now only 1 set of version and db setting
// throughout all Kong instances that 1 KIC instance configures.
//
// When we change that and decide to allow heterogeneous Kong instances to be
// configured by 1 KIC instance then this will have to change.
//
// https://github.com/Kong/kubernetes-ingress-controller/issues/3589

// Gather versioning information from the kong client

// Universal unique identifier for this system.

// Use defaults when not specified.
