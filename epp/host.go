package epp

import (
	"context"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckHost checks the availability of one or more host (nameserver) names.
func (c *Client) CheckHost(ctx context.Context, host *frames.HostCheckType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}

// InfoHost retrieves detailed information about a host including IP addresses and status.
func (c *Client) InfoHost(ctx context.Context, host *frames.HostInfoType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}

// CreateHost creates a new host object with the specified name and IP addresses.
func (c *Client) CreateHost(ctx context.Context, host *frames.HostCreateType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}

// UpdateHost modifies host information such as adding or removing IP addresses.
func (c *Client) UpdateHost(ctx context.Context, host *frames.HostUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}

// DeleteHost removes a host object from the registry.
func (c *Client) DeleteHost(ctx context.Context, host *frames.HostDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}
