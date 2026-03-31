package epp

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type KeepAliveManager struct {
	client   *Client
	interval time.Duration
	stopChan chan struct{}
	running  bool
}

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

func (k *KeepAliveManager) Start(ctx context.Context) {
	if k.running {
		return
	}
	k.running = true

	go func() {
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
				k.running = false
				return
			case <-ctx.Done():
				k.running = false
				return
			}
		}
	}()
}

func (k *KeepAliveManager) Stop() {
	if k.running {
		close(k.stopChan)
	}
}

func (k *KeepAliveManager) sendHello(ctx context.Context) error {
	helloXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
  <hello/>
</epp>`)

	helloCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err := k.client.Send(helloCtx, helloXML)
	return err
}
