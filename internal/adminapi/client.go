package adminapi

import (
	"context"
	"sync"

	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	k8stypes "k8s.io/apimachinery/pkg/types"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/util"
	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// Client is a wrapper around raw *kong.Client. It's advised to pass this wrapper across the codebase, and
// fallback to the underlying *kong.Client only when it's passed to external functions that require
// it. Also, where it's possible, use a specific Abstract*Service interfaces that *kong.Client includes.
// Each Client holds its own PluginSchemaStore to cache plugins' schemas as they may theoretically differ between
// instances.
type Client struct {
	adminAPIClient      *kong.Client
	pluginSchemaStore   *util.PluginSchemaStore
	isKonnect           bool
	konnectControlPlane string

	lastCacheStoresHash store.SnapshotHash

	lastConfigSHALock sync.RWMutex
	lastConfigSHA     []byte
	// podRef (optional) describes the Pod that the Client communicates with.
	podRef *k8stypes.NamespacedName
}

// NewClient creates an Admin API client that is to be used with a regular Admin API exposed by Kong Gateways.
func NewClient(c *kong.Client) *Client { _ = "STUB: not implemented"; return nil }

// NewTestClient creates a client for test purposes.
func NewTestClient(address string) (*Client, error) { _ = "STUB: not implemented"; return nil, nil }

type KonnectClient struct {
	Client
	consumersSyncDisabled bool
	backoffStrategy       UpdateBackoffStrategy
}

// NewKonnectClient creates an Admin API client that is to be used with a Konnect Control Plane Admin API.
func NewKonnectClient(c *kong.Client, controlPlane string, consumersSyncDisabled bool) *KonnectClient {
	_ = "STUB: not implemented"
	return nil
}

func (c *KonnectClient) BackoffStrategy() UpdateBackoffStrategy {
	_ = "STUB: not implemented"
	return *new(UpdateBackoffStrategy)
}

func (c *KonnectClient) ConsumersSyncDisabled() bool { _ = "STUB: not implemented"; return false }

// AdminAPIClient returns an underlying go-kong's Admin API client.
func (c *Client) AdminAPIClient() *kong.Client { _ = "STUB: not implemented"; return nil }

// BaseRootURL returns a base address used for communicating with the Admin API.
func (c *Client) BaseRootURL() string { _ = "STUB: not implemented"; return "" }

func (c *Client) NodeID(ctx context.Context) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// IsReady returns nil if the Admin API is ready to serve requests.
func (c *Client) IsReady(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// GetKongVersion returns version of the kong gateway.
func (c *Client) GetKongVersion(ctx context.Context) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func extractStringFromRoot(data map[string]any, key string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// PluginSchemaStore returns client's PluginSchemaStore.
func (c *Client) PluginSchemaStore() *util.PluginSchemaStore { _ = "STUB: not implemented"; return nil }

// IsKonnect tells if a client is used for communication with Konnect Control Plane Admin API.
func (c *Client) IsKonnect() bool {
	_ = "STUB: not implemented"

	// KonnectControlPlane gets a unique identifier of a Konnect's Control Plane that config should
	// be synchronised with. Empty in case of non-Konnect clients.
	return false
}

func (c *Client) KonnectControlPlane() string { _ = "STUB: not implemented"; return "" }

// SetLastCacheStoresHash overrides last cache stores hash.
func (c *Client) SetLastCacheStoresHash(s store.SnapshotHash) { _ = "STUB: not implemented"; return }

// LastCacheStoresHash returns a checksum of the last successful cache stores push.
func (c *Client) LastCacheStoresHash() store.SnapshotHash {
	_ = "STUB: not implemented"
	return *new(store.SnapshotHash)
}

// SetLastConfigSHA overrides last config SHA.
func (c *Client) SetLastConfigSHA(s []byte) { _ = "STUB: not implemented"; return }

// LastConfigSHA returns a checksum of the last successful configuration push.
func (c *Client) LastConfigSHA() []byte { _ = "STUB: not implemented"; return nil }

// AttachPodReference allows attaching a Pod reference to the client. Should be used in case we know what Pod the client
// will communicate with (e.g. when the gateway service discovery is used).
func (c *Client) AttachPodReference(podNN k8stypes.NamespacedName) {
	_ = "STUB: not implemented"

	// PodReference returns an optional reference to the Pod the client communicates with.
	return
}

func (c *Client) PodReference() (k8stypes.NamespacedName, bool) {
	_ = "STUB: not implemented"
	return *new(k8stypes.NamespacedName), false
}

type ClientFactory struct {
	logger     logr.Logger
	workspace  string
	opts       managercfg.AdminAPIClientConfig
	adminToken string
}

func NewClientFactoryForWorkspace(
	logger logr.Logger,
	workspace string,
	clientOpts managercfg.AdminAPIClientConfig,
	adminToken string,
) ClientFactory {
	_ = "STUB: not implemented"
	return *new(ClientFactory)
}

func (cf ClientFactory) CreateAdminAPIClient(ctx context.Context, discoveredAdminAPI DiscoveredAdminAPI) (*Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
