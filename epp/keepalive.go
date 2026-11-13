package epp

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

// KeepAliveManager periodically sends <hello> so an idle session is not closed
// by the server's inactivity timeout. Because Client.Send is serialized, the
// keep-alive never interleaves with user commands on the same connection.
// RFC 5730 Section 2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.3
type KeepAliveManager struct {
	client   *Client
	interval time.Duration
	stopChan chan struct{}
	stopOnce sync.Once
	running  atomic.Bool
}

// NewKeepAliveManager creates a manager; a non-positive interval defaults to 5 minutes.
func NewKeepAliveManager(client *Client, interval time.Duration) *KeepAliveManager {
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	return &KeepAliveManager{
		client:   client,
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

// Start launches the keep-alive loop. It is a no-op if already running.
// The loop ends on Stop or when ctx is cancelled.
func (k *KeepAliveManager) Start(ctx context.Context) {
	if !k.running.CompareAndSwap(false, true) {
		return
	}

	go func() {
		defer k.running.Store(false)
		ticker := time.NewTicker(k.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if err := k.sendHello(ctx); err != nil {
					k.client.Logger.Error("Keep-alive hello failed", zap.Error(err))
				} else {
					k.client.Logger.Debug("Keep-alive hello sent successfully")
				}
			case <-k.stopChan:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}

// Stop ends the keep-alive loop. Safe to call more than once.
func (k *KeepAliveManager) Stop() {
	k.stopOnce.Do(func() { close(k.stopChan) })
}

// Running reports whether the loop is active.
func (k *KeepAliveManager) Running() bool { return k.running.Load() }

func (k *KeepAliveManager) sendHello(ctx context.Context) error {
	helloCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := k.client.Hello(helloCtx)
	return err
}
