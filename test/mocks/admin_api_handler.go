package mocks

import (
	"net/http"
	"sync/atomic"
	"testing"
)

const mockConsumerError = `{
    "code": 2,
    "fields": {
        "@entity": [
            "at least one of these fields must be non-empty: 'custom_id', 'username'"
        ],
        "fake": "unknown field"
    },
    "message": "2 schema violations (at least one of these fields must be non-empty: 'custom_id', 'username'; fake: unknown field)",
    "name": "schema violation"
}`

// AdminAPIHandler is a mock implementation of the Admin API. It only implements the endpoints that are
// required for the tests.
type AdminAPIHandler struct {
	mux *http.ServeMux
	t   *testing.T

	// version is the version string returned by mocked Kong instance, default is set to versions.KICv3VersionCutoff (3.4.1).
	version string

	// ready is a flag that indicates whether the server should return a 200 OK or a 503 Service Unavailable.
	// It's set to true by default.
	ready bool

	// workspaceExists makes `/workspace/workspaces/:id` return 200 when true, or 404 otherwise.
	workspaceExists bool

	// workspaceWasCreated is set to true when a workspace `POST /workspaces` was called.
	workspaceWasCreated atomic.Bool

	// configurationHash specifies the configuration hash of mocked Kong instance
	// return in /status response.
	configurationHash string

	// config holds the previously received config via `POST /config`.
	// It is returned when `GET /config` requests are received.
	config []byte

	// configPostErrorBody contains the error body which will be returned when
	// responding to a `POST /config` request.
	configPostErrorBody []byte

	// configPostErrorOnlyOnFirstRequest is a flag that indicates whether the error should be returned only on the first
	// request to `POST /config`.
	configPostErrorOnlyOnFirstRequest bool

	// configPostCalled is a flag that indicates whether the `POST /config` endpoint was called.
	configPostCalled bool

	// rootResponse is the response body served by the admin API root "GET /" endpoint.
	rootResponse []byte
}

type AdminAPIHandlerOpt func(h *AdminAPIHandler)

func WithConfigurationHash(hash string) AdminAPIHandlerOpt {
	_ = "STUB: not implemented"
	return *new(AdminAPIHandlerOpt)
}

func WithWorkspaceExists(exists bool) AdminAPIHandlerOpt {
	_ = "STUB: not implemented"
	return *new(AdminAPIHandlerOpt)
}

func WithReady(ready bool) AdminAPIHandlerOpt {
	_ = "STUB: not implemented"
	return *new(AdminAPIHandlerOpt)
}

// WithVersion sets the version string returned by mocked Kong instance.
// If version is empty, the default version is used.
func WithVersion(version string) AdminAPIHandlerOpt {
	_ = "STUB: not implemented"
	return *new(AdminAPIHandlerOpt)
}

func WithConfigPostError(errorbody []byte) AdminAPIHandlerOpt {
	_ = "STUB: not implemented"
	return *new(AdminAPIHandlerOpt)
}

func WithRoot(response []byte) AdminAPIHandlerOpt {
	_ = "STUB: not implemented"
	return *new(AdminAPIHandlerOpt)
}

func WithConfigPostErrorOnlyOnFirstRequest() AdminAPIHandlerOpt {
	_ = "STUB: not implemented"
	return *new(AdminAPIHandlerOpt)
}

func NewAdminAPIHandler(t *testing.T, opts ...AdminAPIHandlerOpt) *AdminAPIHandler {
	_ = "STUB: not implemented"
	return nil
}

// The handler for the status call in a specific workspace.

// These endpoints are only used for the DB mode test. They always return empty responses for GETs and a fake error
// for POSTs and PUTs, to test error handling.

// This should technically be the below 404. The mux termination for handling "/consumers/" and
// "/consumers/<something>" isn't behaving as expected and always returns this less specific endpoint.
// Returning the expected 404 here breaks GDR because it can't find the list of existing consumers.
// Returning the 200 list response even for more specific queries is apparently fine for the purposes of the
// test, so we do so as a hack to get to the endpoint we care about, "POST/PUT /consumers/<maybe something>".
//
// w.WriteHeader(http.StatusNotFound)
// _, _ = w.Write([]byte(`{ "message": "Not found" }`))
//

func (m *AdminAPIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	// this path gets spammed by the readiness checker and shouldn't be of interest for logging
	return
}

func (m *AdminAPIHandler) WasWorkspaceCreated() bool { _ = "STUB: not implemented"; return false }

func formatDefaultDBLessRootResponse(version string) []byte { _ = "STUB: not implemented"; return nil }

func formatDBLessStatusResponseWithConfigurationHash(hash string) []byte {
	_ = "STUB: not implemented"
	return nil
}

const defaultDBLessStatusResponseWithoutConfigurationHash = `{
	"memory": {
	  "workers_lua_vms": [
		{
		  "http_allocated_gc": "43.99 MiB",
		  "pid": 1260
		},
		{
		  "http_allocated_gc": "43.98 MiB",
		  "pid": 1261
		}
	  ],
	  "lua_shared_dicts": {
		"kong_secrets": {
		  "allocated_slabs": "0.04 MiB",
		  "capacity": "5.00 MiB"
		},
		"prometheus_metrics": {
		  "allocated_slabs": "0.04 MiB",
		  "capacity": "5.00 MiB"
		},
		"kong": {
		  "allocated_slabs": "0.04 MiB",
		  "capacity": "5.00 MiB"
		},
		"kong_locks": {
		  "allocated_slabs": "0.06 MiB",
		  "capacity": "8.00 MiB"
		},
		"kong_healthchecks": {
		  "allocated_slabs": "0.04 MiB",
		  "capacity": "5.00 MiB"
		},
		"kong_cluster_events": {
		  "allocated_slabs": "0.04 MiB",
		  "capacity": "5.00 MiB"
		},
		"kong_rate_limiting_counters": {
		  "allocated_slabs": "0.08 MiB",
		  "capacity": "12.00 MiB"
		},
		"kong_core_db_cache": {
		  "allocated_slabs": "0.76 MiB",
		  "capacity": "128.00 MiB"
		},
		"kong_core_db_cache_miss": {
		  "allocated_slabs": "0.08 MiB",
		  "capacity": "12.00 MiB"
		},
		"kong_db_cache": {
		  "allocated_slabs": "0.76 MiB",
		  "capacity": "128.00 MiB"
		},
		"kong_db_cache_miss": {
		  "allocated_slabs": "0.08 MiB",
		  "capacity": "12.00 MiB"
		}
	  }
	},
	"server": {
	  "connections_reading": 0,
	  "total_requests": 615,
	  "connections_writing": 3,
	  "connections_handled": 615,
	  "connections_waiting": 0,
	  "connections_accepted": 615,
	  "connections_active": 3
	}
}`

// convertReceivedJSONConfigIntoGetConfigResponse converts the received JSON config into a response for a `GET /config` request.
// That's the way Kong Gateway behaves and to satisfy kong.Client expectations we need to do the same in the mock server.
func convertReceivedJSONConfigIntoGetConfigResponse(t *testing.T, jsonConfig []byte) []byte {
	_ = "STUB: not implemented"
	return nil
}
