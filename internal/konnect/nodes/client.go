package nodes

import (
	"context"
	"net/http"

	managercfg "github.com/kong/kubernetes-ingress-controller/v3/pkg/manager/config"
)

// Client is used for sending requests to Konnect Node API.
// It can be used to register Nodes in Konnect's Control Planes.
type Client struct {
	address        string
	controlPlaneID string
	httpClient     *http.Client
}

// KicNodeAPIPathPattern is the path pattern for KIC node operations.
var KicNodeAPIPathPattern = "%s/kic/api/control-planes/%s/v1/kic-nodes"

// NewClient creates a Node API Konnect client.
func NewClient(cfg managercfg.KonnectConfig) (*Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Client) kicNodeAPIEndpoint() string { _ = "STUB: not implemented"; return "" }

func (c *Client) kicNodeAPIEndpointWithNodeID(nodeID string) string {
	_ = "STUB: not implemented"
	return ""
}

func (c *Client) CreateNode(ctx context.Context, req *CreateNodeRequest) (*CreateNodeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Client) UpdateNode(ctx context.Context, nodeID string, req *UpdateNodeRequest) (*UpdateNodeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ListAllNodes call ListNodes() repeatedly to get all nodes in a control plane.
func (c *Client) ListAllNodes(ctx context.Context) ([]*NodeItem, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if konnect returns that there is a next page, the nodes are not all
// listed and we should start listing from the returned NextCursor.

func (c *Client) listNodes(ctx context.Context, nextCursor string) (*ListNodeResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Client) DeleteNode(ctx context.Context, nodeID string) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Client) GetNode(ctx context.Context, nodeID string) (*NodeItem, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// isOKStatusCode returns true if the input HTTP status code is 2xx, in [200,300).
func isOKStatusCode(code int) bool { _ = "STUB: not implemented"; return false }

// maxFirst64Bytes returns the first 64 bytes of the input byte slice as a string for debug purposes.
func maxFirst64Bytes(b []byte) string { _ = "STUB: not implemented"; return "" }
