package epp

import (
	"context"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckHost implements the EPP <check> command for host (nameserver) objects.
// RFC 5732 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.1
//
// Returns availability information for each queried fully-qualified host name.
func (c *Client) CheckHost(ctx context.Context, host *frames.HostCheckType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}

// InfoHost implements the EPP <info> command for host objects.
// RFC 5732 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.2
//
// Returns the host record including glue IP addresses (for in-bailiwick hosts)
// and status codes.
func (c *Client) InfoHost(ctx context.Context, host *frames.HostInfoType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}

// CreateHost implements the EPP <create> command for host objects.
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
//
// IP addresses are required only for in-bailiwick hosts (where the host name
// falls under a TLD the registry operates). Out-of-bailiwick hosts MUST be
// created without glue.
func (c *Client) CreateHost(ctx context.Context, host *frames.HostCreateType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}

// UpdateHost implements the EPP <update> command for host objects.
// RFC 5732 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.5
//
// Adds or removes IP addresses and status values; the chg block renames the host.
func (c *Client) UpdateHost(ctx context.Context, host *frames.HostUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}

// DeleteHost implements the EPP <delete> command for host objects.
// RFC 5732 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.2
//
// Fails with result code 2305 if the host is linked to any domain. The caller
// must update or remove dependent domains first.
func (c *Client) DeleteHost(ctx context.Context, host *frames.HostDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host")
}
