package epp

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// ShutdownManager performs a graceful session end (<logout> then close) on
// demand or on SIGINT/SIGTERM.
// RFC 5730 Section 2.9.1.2: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.2
type ShutdownManager struct {
	client        *Client
	shutdownOnce  sync.Once
	shutdownChan  chan struct{}
	gracePeriod   time.Duration
	logoutTimeout time.Duration
}

// NewShutdownManager creates a manager for client with a 10s logout timeout.
func NewShutdownManager(client *Client) *ShutdownManager {
	return &ShutdownManager{
		client:        client,
		shutdownChan:  make(chan struct{}),
		gracePeriod:   30 * time.Second,
		logoutTimeout: 10 * time.Second,
	}
}

// SetGracePeriod is reserved for callers that want to wait for in-flight work
// before calling Shutdown; the manager itself does not sleep.
func (sm *ShutdownManager) SetGracePeriod(d time.Duration) { sm.gracePeriod = d }

// GracePeriod returns the configured grace period.
func (sm *ShutdownManager) GracePeriod() time.Duration { return sm.gracePeriod }

// SetLogoutTimeout bounds how long Shutdown waits for the <logout> response.
func (sm *ShutdownManager) SetLogoutTimeout(d time.Duration) { sm.logoutTimeout = d }

// HandleSignals triggers Shutdown on SIGINT or SIGTERM.
func (sm *ShutdownManager) HandleSignals() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		sm.logger().Info("Received signal, initiating graceful shutdown", zap.String("signal", sig.String()))
		sm.Shutdown()
	}()
}

func (sm *ShutdownManager) logger() *zap.Logger {
	if sm.client == nil || sm.client.Logger == nil {
		return zap.NewNop()
	}
	return sm.client.Logger
}

// Shutdown logs out and closes the connection exactly once.
func (sm *ShutdownManager) Shutdown() {
	sm.shutdownOnce.Do(func() {
		close(sm.shutdownChan)
		log := sm.logger()

		if sm.client == nil || !sm.client.IsConnected() {
			log.Debug("No active EPP connection to close")
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), sm.logoutTimeout)
		defer cancel()

		log.Debug("Sending EPP logout command")
		if _, err := sm.client.Logout(ctx); err != nil {
			log.Error("Logout failed", zap.Error(err))
		} else {
			log.Debug("EPP logout successful")
		}

		if err := sm.client.Close(); err != nil {
			log.Error("Error closing connection", zap.Error(err))
		} else {
			log.Debug("EPP connection closed")
		}
	})
}

// Done is closed once Shutdown has run.
func (sm *ShutdownManager) Done() <-chan struct{} { return sm.shutdownChan }
