package epp

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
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
		log.Printf("Received signal: %v, initiating graceful shutdown", sig)
		sm.Shutdown()
	}()
}

func (sm *ShutdownManager) Shutdown() {
	sm.shutdownOnce.Do(func() {
		close(sm.shutdownChan)

		if sm.client == nil || !sm.client.IsConnected() {
			log.Println("No active EPP connection to close")
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), sm.logoutTimeout)
		defer cancel()

		log.Println("Sending EPP logout command...")
		_, err := sm.client.Logout(ctx)
		if err != nil {
			log.Printf("Logout failed: %v", err)
		} else {
			log.Println("EPP logout successful")
		}

		if err := sm.client.Close(); err != nil {
			log.Printf("Error closing connection: %v", err)
		} else {
			log.Println("EPP connection closed")
		}
	})
}

func (sm *ShutdownManager) Done() <-chan struct{} {
	return sm.shutdownChan
}
