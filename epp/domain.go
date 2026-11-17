package epp

import (
	"context"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CheckDomain implements the EPP <check> command for domain objects.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
//
// Decode the response with frames.DomainCheckDataType. A launch-phase claims
// check (RFC 8334 Section 3.1) is sent by attaching a LaunchCheckExtensionType.
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain check")
}

// InfoDomain implements the EPP <info> command for domain objects.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
//
// Decode the response with frames.DomainInfoDataType; DNSSEC data arrives in
// the <extension> block as frames.DNSSECExtensionInfoDataType (RFC 5910 Section 5.1)
// and RGP status as frames.RgpInfoDataType (RFC 3915 Section 4).
func (c *Client) InfoDomain(ctx context.Context, domain *frames.DomainInfoType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain info")
}

// CreateDomain implements the EPP <create> command for domain objects.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// Decode the response with frames.DomainCreateDataType. DNSSEC (RFC 5910
// Section 5.2) and launch phase (RFC 8334 Section 3.3) data go in the extension.
func (c *Client) CreateDomain(ctx context.Context, domain *frames.DomainCreateType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain create")
}

// UpdateDomain implements the EPP <update> command for domain objects.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
//
// At least one of <add>, <rem> or <chg> must be present. DNSSEC changes
// (RFC 5910 Section 5.3) go in the extension.
func (c *Client) UpdateDomain(ctx context.Context, domain *frames.DomainUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain update")
}

// RenewDomain implements the EPP <renew> command for domain objects.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
//
// <curExpDate> must match the registry's current expiry date. Decode the
// response with frames.DomainRenewDataType.
func (c *Client) RenewDomain(ctx context.Context, domain *frames.DomainRenewType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain renew")
}

// DeleteDomain implements the EPP <delete> command for domain objects.
// RFC 5731 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.2
//
// Registries implementing RFC 3915 move the domain into redemptionPeriod
// instead of removing it immediately; see RestoreDomain.
func (c *Client) DeleteDomain(ctx context.Context, domain *frames.DomainDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain delete")
}

// TransferDomain implements the EPP <transfer> command for domain objects.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
//
// The op attribute selects request, query, approve, reject or cancel.
// Decode the response with frames.DomainTransferDataType.
func (c *Client) TransferDomain(ctx context.Context, domain *frames.DomainTransferTypeCommand) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain transfer")
}

// RestoreDomain sends an RGP restore request (step 1 of 2) as a domain <update>
// with an <rgp:update><rgp:restore op="request"/> extension.
// RFC 3915 Section 3.1: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.1
func (c *Client) RestoreDomain(ctx context.Context, domain *frames.DomainRestoreType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain restore")
}

// RestoreReportDomain sends the RGP restore report (step 2 of 2).
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
func (c *Client) RestoreReportDomain(ctx context.Context, domain *frames.DomainRestoreReportType) ([]byte, error) {
	return c.sendCommand(ctx, domain, "domain restore report")
}
