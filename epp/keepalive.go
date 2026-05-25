package epp

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

// defaultKeepAliveInterval is the default interval between hello frames when
// the caller does not specify one. Five minutes balances liveness probing with
// server-side session resource usage; PANDI typically allows several minutes
// of idle time before pruning sessions.
const defaultKeepAliveInterval = 5 * time.Minute

// keepAliveHelloXML is the EPP <hello/> frame used as a no-op liveness probe.
// RFC 5730 Section 2.9.2.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.1
var keepAliveHelloXML = []byte(`<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
  <hello/>
</epp>`)

// KeepAliveManager periodically sends <hello/> frames on an authenticated EPP
// session to prevent the server from timing out the connection.
// RFC 5730 Section 2.5: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.5
type KeepAliveManager struct {
	client   *Client
	interval time.Duration

	mu       sync.Mutex
	stopChan chan struct{}
	running  bool
}

// NewKeepAliveManager constructs a keep-alive manager bound to the given client.
// If interval <= 0, defaultKeepAliveInterval is used.
func NewKeepAliveManager(client *Client, interval time.Duration) *KeepAliveManager {
	if interval <= 0 {
		interval = defaultKeepAliveInterval
	}
	return &KeepAliveManager{
		client:   client,
		interval: interval,
	}
}

// Start launches the keep-alive goroutine. Subsequent calls while already
// running are no-ops. The goroutine exits when Stop is called or ctx is cancelled.
func (k *KeepAliveManager) Start(ctx context.Context) {
	k.mu.Lock()
	if k.running {
		k.mu.Unlock()
		return
	}
	k.running = true
	k.stopChan = make(chan struct{})
	stop := k.stopChan
	k.mu.Unlock()

	go k.run(ctx, stop)
}

// Stop signals the keep-alive goroutine to exit. Safe to call multiple times.
func (k *KeepAliveManager) Stop() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.running {
		return
	}
	close(k.stopChan)
	k.running = false
}

// run is the keep-alive loop. It sends one hello frame per tick and logs errors
// without terminating, since transient send failures should not stop the loop.
func (k *KeepAliveManager) run(ctx context.Context, stop <-chan struct{}) {
	ticker := time.NewTicker(k.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := k.sendHello(ctx); err != nil {
				k.client.Logger.Error("keep-alive hello failed", zap.Error(err))
				continue
			}
			k.client.Logger.Debug("keep-alive hello sent")
		case <-stop:
			return
		case <-ctx.Done():
			k.markStopped()
			return
		}
	}
}

// markStopped is called when ctx is cancelled so subsequent Stop calls are no-ops.
func (k *KeepAliveManager) markStopped() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.running {
		k.running = false
		// stopChan may still be open if Stop was not called; close it so that
		// callers observing the channel see the termination.
		select {
		case <-k.stopChan:
			// already closed
		default:
			close(k.stopChan)
		}
	}
}

// sendHello dispatches a <hello/> frame with a per-call timeout derived from ctx.
func (k *KeepAliveManager) sendHello(ctx context.Context) error {
	helloCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err := k.client.Send(helloCtx, keepAliveHelloXML)
	return err
}
