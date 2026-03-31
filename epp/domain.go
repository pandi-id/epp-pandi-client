package epp

import (
	"context"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckDomain checks the availability of one or more domain names.
// Returns the EPP response indicating which domains are available for registration.
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// InfoDomain retrieves detailed information about a domain including registration data,
// nameservers, contacts, and status codes.
func (c *Client) InfoDomain(ctx context.Context, domain *frames.DomainInfoType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// CreateDomain registers a new domain name with the specified contacts, nameservers, and registration period.
func (c *Client) CreateDomain(ctx context.Context, domain *frames.DomainCreateType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// UpdateDomain modifies domain attributes including contacts, nameservers, and status codes.
func (c *Client) UpdateDomain(ctx context.Context, domain *frames.DomainUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// RenewDomain extends the registration period of a domain by the specified duration.
func (c *Client) RenewDomain(ctx context.Context, domain *frames.DomainRenewType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// DeleteDomain removes a domain from the registry (typically moves to redemption period first).
func (c *Client) DeleteDomain(ctx context.Context, domain *frames.DomainDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// TransferDomain initiates, queries, approves, rejects, or cancels a domain transfer.
func (c *Client) TransferDomain(ctx context.Context, domain *frames.DomainTransferTypeCommand) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// RestoreDomain recovers a domain from redemption period back to active status (RGP step 1 — restore request).
// RFC 3915 Section 3.1: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.1
func (c *Client) RestoreDomain(ctx context.Context, domain *frames.DomainRestoreType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// RestoreReportDomain submits a restore report after a domain has been restored from redemption (RGP step 2).
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
func (c *Client) RestoreReportDomain(ctx context.Context, domain *frames.DomainRestoreReportType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}
