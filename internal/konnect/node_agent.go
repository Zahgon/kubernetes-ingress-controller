package konnect

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/go-logr/logr"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/clients"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/konnect/nodes"
)

const (
	MinRefreshNodePeriod     = 30 * time.Second
	DefaultRefreshNodePeriod = 60 * time.Second
)

// GatewayInstance is a controlled kong gateway instance.
// its hostname and version will be used to update status of nodes corresponding to the instance in konnect.
type GatewayInstance struct {
	Hostname string
	Version  string
	NodeID   string
}

// GatewayInstanceGetter is the interface to get currently running gateway instances in the kubernetes cluster.
type GatewayInstanceGetter interface {
	GetGatewayInstances(ctx context.Context) ([]GatewayInstance, error)
}

type GatewayClientsChangesNotifier interface {
	SubscribeToGatewayClientsChanges(ctx context.Context) (<-chan struct{}, bool)
}

type ManagerInstanceID interface {
	String() string
}

// NodeClient is the interface to Konnect Control Plane Node API.
type NodeClient interface {
	CreateNode(ctx context.Context, req *nodes.CreateNodeRequest) (*nodes.CreateNodeResponse, error)
	UpdateNode(ctx context.Context, nodeID string, req *nodes.UpdateNodeRequest) (*nodes.UpdateNodeResponse, error)
	DeleteNode(ctx context.Context, nodeID string) error
	ListAllNodes(ctx context.Context) ([]*nodes.NodeItem, error)
}

type Ticker interface {
	Stop()
	Channel() <-chan time.Time
	Reset(time.Duration)
}

// NodeAgent gets the running status of KIC node and controlled kong gateway nodes,
// and update their statuses to konnect.
type NodeAgent struct {
	hostname string
	version  string

	logger logr.Logger

	nodeClient    NodeClient
	refreshPeriod time.Duration
	refreshTicker Ticker

	gatewayConfigStatus    clients.GatewayConfigApplyStatus
	konnectConfigStatus    clients.KonnectConfigUploadStatus
	configStatus           atomic.Value
	configStatusSubscriber clients.ConfigStatusSubscriber

	gatewayInstanceGetter         GatewayInstanceGetter
	gatewayClientsChangesNotifier GatewayClientsChangesNotifier
	managerInstanceID             ManagerInstanceID
}

type NodeAgentOpt func(*NodeAgent)

// WithRefreshTicker sets the refresh ticker of node agent.
func WithRefreshTicker(ticker Ticker) NodeAgentOpt {
	_ = "STUB: not implemented"
	return *new(NodeAgentOpt)
}

// NewNodeAgent creates a new node agent.
// hostname and version are hostname and version of KIC.
func NewNodeAgent(
	hostname string,
	version string,
	refreshPeriod time.Duration,
	logger logr.Logger,
	client NodeClient,
	configStatusSubscriber clients.ConfigStatusSubscriber,
	gatewayGetter GatewayInstanceGetter,
	gatewayClientsChangesNotifier GatewayClientsChangesNotifier,
	managerInstanceID ManagerInstanceID,
	opts ...NodeAgentOpt,
) *NodeAgent {
	_ = "STUB: not implemented"
	return nil
}

// Start runs the process of maintaining and uploading of KIC and kong gateway nodes.
func (a *NodeAgent) Start(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Do not return here as we don't want NodeAgent to affect the manager health.
// If we returned, it would cause the manager to exit.

// Run the goroutines only in case we succeeded to run initial update of nodes.

// We're waiting here as that's the manager.Runnable interface requirement to block until the context is done.

// NeedLeaderElection implements LeaderElectionRunnable interface to ensure that the node agent is run only when
// the KIC instance is elected a leader.
func (a *NodeAgent) NeedLeaderElection() bool {
	_ = "STUB: not implemented"

	// updateNodeLoop runs the loop to update status of KIC and kong gateway nods periodically.
	return false
}

func (a *NodeAgent) updateNodeLoop(ctx context.Context) { _ = "STUB: not implemented"; return }

// sortNodesByLastPing sort nodes by descending order of last ping time
// so that nodes are sorted by the newest order.
func sortNodesByLastPing(nodes []*nodes.NodeItem) { _ = "STUB: not implemented"; return }

// subscribeConfigStatus subscribes and updates KIC status on translating and applying configurations to kong gateway.
func (a *NodeAgent) subscribeConfigStatus(ctx context.Context) { _ = "STUB: not implemented"; return }

func (a *NodeAgent) maybeUpdateConfigStatus(ctx context.Context) { _ = "STUB: not implemented"; return }

func (a *NodeAgent) subscribeToGatewayClientsChanges(ctx context.Context) {
	_ = "STUB: not implemented"
	return
}

// There are no changes of gateway clients going to happen, we don't have to watch them.

// updateKICNode updates status of KIC node in konnect.
func (a *NodeAgent) updateKICNode(ctx context.Context, existingNodes []*nodes.NodeItem) error {
	_ = "STUB: not implemented"
	return nil
}

// save all nodes with same name as current KIC node, update the latest one and delete others.

// delete the nodes with different name of the current node, since only on KIC node is allowed in the control plane.

// sort nodes by last ping and reserve the latest node.

// create a new node if there is no existing node with same name as the current KIC node.

// update the node with latest last ping time.

// treat more nodes with the same name as outdated, and remove them.

// updateGatewayNodes updates status of controlled kong gateway nodes to konnect.
func (a *NodeAgent) updateGatewayNodes(ctx context.Context, existingNodes []*nodes.NodeItem) error {
	_ = "STUB: not implemented"
	return nil
}

// hostname in existing nodes, should create a new node.

// sort the nodes by last ping, and only reserve the latest node.

// update the latest node.

// succeeded to update node, remove the other outdated nodes.

// delete nodes with no corresponding gateway pod.

// updateNodes updates current status of KIC and controlled kong gateway nodes.
func (a *NodeAgent) updateNodes(ctx context.Context) error {
	_ = "STUB: not implemented"
	// Reset the ticker after updating nodes to make sure the next ticker-triggered update happens after refreshPeriod.
	return nil
}

// GatewayClientGetter gets gateway instances from admin API clients.
type GatewayClientGetter struct {
	logger          logr.Logger
	clientsProvider clients.AdminAPIClientsProvider
}

var _ GatewayInstanceGetter = &GatewayClientGetter{}

// NewGatewayClientGetter creates a GatewayClientGetter to get gateway instances from client provider.
func NewGatewayClientGetter(logger logr.Logger, clientsProvider clients.AdminAPIClientsProvider) *GatewayClientGetter {
	_ = "STUB: not implemented"
	return nil
}

// GetGatewayInstances gets gateway instances from currently available gateway API clients.
func (p *GatewayClientGetter) GetGatewayInstances(ctx context.Context) ([]GatewayInstance, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// TODO: get version of each kong gateway instance behind clients:
// https://github.com/Kong/kubernetes-ingress-controller/issues/3590

// use "gateway_address" as hostname of konnect node.
