package epp

import (
	"context"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CheckHost implements the EPP <check> command for host objects.
// RFC 5732 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.1
//
// Decode the response with frames.HostCheckDataType.
func (c *Client) CheckHost(ctx context.Context, host *frames.HostCheckType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host check")
}

// InfoHost implements the EPP <info> command for host objects.
// RFC 5732 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.2
//
// Decode the response with frames.HostInfoDataType.
func (c *Client) InfoHost(ctx context.Context, host *frames.HostInfoType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host info")
}

// CreateHost implements the EPP <create> command for host objects.
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
//
// Glue addresses (<host:addr>) are required for hosts under a domain the
// registry is authoritative for, and must be omitted for external hosts.
func (c *Client) CreateHost(ctx context.Context, host *frames.HostCreateType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host create")
}

// UpdateHost implements the EPP <update> command for host objects.
// RFC 5732 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.5
func (c *Client) UpdateHost(ctx context.Context, host *frames.HostUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host update")
}

// DeleteHost implements the EPP <delete> command for host objects.
// RFC 5732 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.2
//
// A host that is still delegated by a domain cannot be deleted (result 2305).
func (c *Client) DeleteHost(ctx context.Context, host *frames.HostDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, host, "host delete")
}
