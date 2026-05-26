package helpers

import (
	"context"
	"net"
	"sync"
)

// TCPProxy is a simple server that forwards TCP connections to a given destination.
// It can be used to simulate network failures by stopping accepting new connections and interrupting existing ones.
type TCPProxy struct {
	destination string
	address     string
	listener    net.Listener

	// interruptSignalChs is a list of channels that are used to interrupt connections.
	interruptSignalChs []chan struct{}
	// shouldHandleNewConnections is a flag that indicates whether new connections should be accepted.
	shouldHandleNewConnections bool

	mu sync.RWMutex
}

func NewTCPProxy(destination string) (*TCPProxy, error) { _ = "STUB: not implemented"; return nil, nil }

// Run starts connections accepting loop and blocks until the context is canceled.
func (p *TCPProxy) Run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Address returns the address of the proxy.
func (p *TCPProxy) Address() string {
	_ = "STUB: not implemented"

	// StopHandlingConnections stops handling connections by interrupting all existing connections and immediately closing
	// new connections.
	return ""
}

func (p *TCPProxy) StopHandlingConnections() { _ = "STUB: not implemented"; return }

// Interrupt all connections.

// Ensure no new connections are accepted.

// StartHandlingConnections starts handling new connections.
func (p *TCPProxy) StartHandlingConnections() { _ = "STUB: not implemented"; return }

func (p *TCPProxy) handleConnection(src net.Conn, interruptSignalCh chan struct{}) {
	_ = "STUB: not implemented"
	return
}

func (p *TCPProxy) copy(dst, src net.Conn, doneCh chan struct{}) { _ = "STUB: not implemented"; return }

func (p *TCPProxy) shouldHandleConnections() bool { _ = "STUB: not implemented"; return false }

func (p *TCPProxy) newInterruptSignalCh() chan struct{} { _ = "STUB: not implemented"; return nil }
