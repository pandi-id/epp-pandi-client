package epp

import (
	"context"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckDomain implements the EPP <check> command for domain objects.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
//
// Returns availability information for each queried domain name. Up to 15
// names may be checked in a single command per most registry policies.
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// InfoDomain implements the EPP <info> command for domain objects.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
//
// Returns the full domain record including registrant, contacts, nameservers,
// status codes, and key dates. Some fields (authInfo, contacts) are only
// returned to the sponsoring registrar.
func (c *Client) InfoDomain(ctx context.Context, domain *frames.DomainInfoType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// CreateDomain implements the EPP <create> command for domain objects.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// Registers a new domain with the supplied registrant, contacts, nameservers,
// and authInfo. Optional extensions (DNSSEC, Launch, Fee) may be attached via
// DomainCreateType.SetExtension.
func (c *Client) CreateDomain(ctx context.Context, domain *frames.DomainCreateType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// UpdateDomain implements the EPP <update> command for domain objects.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
//
// Adds, removes, or changes domain attributes. Status codes, nameservers, and
// contacts can be added or removed; registrant and authInfo can be changed.
// At least one of add/rem/chg must be present.
func (c *Client) UpdateDomain(ctx context.Context, domain *frames.DomainUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// RenewDomain implements the EPP <renew> command for domain objects.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
//
// Extends the registration period. curExpDate MUST match the server-side
// expiry to prevent accidental double-renewal.
func (c *Client) RenewDomain(ctx context.Context, domain *frames.DomainRenewType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// DeleteDomain implements the EPP <delete> command for domain objects.
// RFC 5731 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.2
//
// In gTLDs and most ccTLDs (including .id) the domain enters the redemption
// grace period (pendingDelete + rgp:redemptionPeriod) instead of being purged
// immediately. Use RestoreDomain within the grace window to recover it.
func (c *Client) DeleteDomain(ctx context.Context, domain *frames.DomainDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// TransferDomain implements the EPP <transfer> command for domain objects.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
//
// The op attribute selects the transfer sub-operation: request/query/approve/
// reject/cancel. ICANN's Transfer Policy gives the losing registrar 5 calendar
// days to respond before the server auto-approves (serverApproved).
func (c *Client) TransferDomain(ctx context.Context, domain *frames.DomainTransferTypeCommand) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// RestoreDomain implements the EPP <update> + RGP restore-request extension.
// RFC 3915 Section 3.1: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.1
//
// Step 1 of 2 in the redemption-recovery flow. The server returns 1000 and
// moves the domain to pendingRestore status. The client must follow up with
// RestoreReportDomain within the report window (typically 7 days).
func (c *Client) RestoreDomain(ctx context.Context, domain *frames.DomainRestoreType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}

// RestoreReportDomain implements the EPP <update> + RGP restore-report extension.
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
//
// Step 2 of 2: submits pre/post WHOIS snapshots, restore reason, and the two
// required attestation statements. Failure to submit the report within the
// window causes the restore to be rolled back.
func (c *Client) RestoreReportDomain(ctx context.Context, domain *frames.DomainRestoreReportType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain")
}
