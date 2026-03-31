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

type ShutdownManager struct {
	client        *Client
	shutdownOnce  sync.Once
	shutdownChan  chan struct{}
	gracePeriod   time.Duration
	logoutTimeout time.Duration
}

func NewShutdownManager(client *Client) *ShutdownManager {
	return &ShutdownManager{
		client:        client,
		shutdownChan:  make(chan struct{}),
		gracePeriod:   30 * time.Second,
		logoutTimeout: 10 * time.Second,
	}
}

func (sm *ShutdownManager) SetGracePeriod(d time.Duration) {
	sm.gracePeriod = d
}

func (sm *ShutdownManager) SetLogoutTimeout(d time.Duration) {
	sm.logoutTimeout = d
}

func (sm *ShutdownManager) HandleSignals() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		sm.client.Logger.Info("Received signal, initiating graceful shutdown", zap.String("signal", sig.String()))
		sm.Shutdown()
	}()
}

func (sm *ShutdownManager) Shutdown() {
	sm.shutdownOnce.Do(func() {
		close(sm.shutdownChan)

		if sm.client == nil || !sm.client.IsConnected() {
			sm.client.Logger.Debug("No active EPP connection to close")
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), sm.logoutTimeout)
		defer cancel()

		sm.client.Logger.Debug("Sending EPP logout command")
		_, err := sm.client.Logout(ctx)
		if err != nil {
			sm.client.Logger.Error("Logout failed", zap.Error(err))
		} else {
			sm.client.Logger.Debug("EPP logout successful")
		}

		if err := sm.client.Close(); err != nil {
			sm.client.Logger.Error("Error closing connection", zap.Error(err))
		} else {
			sm.client.Logger.Debug("EPP connection closed")
		}
	})
}

func (sm *ShutdownManager) Done() <-chan struct{} {
	return sm.shutdownChan
}
