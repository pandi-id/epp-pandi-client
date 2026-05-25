package epp

import (
	"context"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckContact implements the EPP <check> command for contact objects.
// RFC 5733 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.1
//
// Returns availability information for each queried contact ID.
func (c *Client) CheckContact(ctx context.Context, contact *frames.ContactCheckType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// InfoContact implements the EPP <info> command for contact objects.
// RFC 5733 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.2
//
// Returns the full contact record. Sensitive fields (authInfo, voice, fax,
// email, postal address) may be redacted by the server when the requesting
// registrar is not the sponsoring registrar.
func (c *Client) InfoContact(ctx context.Context, contact *frames.ContactInfoType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// CreateContact implements the EPP <create> command for contact objects.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
//
// Creates a new contact with the supplied postal info, email, voice/fax, and
// authInfo. Server returns the assigned ROID along with the contact ID.
func (c *Client) CreateContact(ctx context.Context, contact *frames.ContactCreateType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// UpdateContact implements the EPP <update> command for contact objects.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
//
// Adds or removes status values and changes postal/email/phone/authInfo/
// disclose fields. At least one of add/rem/chg must be present.
func (c *Client) UpdateContact(ctx context.Context, contact *frames.ContactUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// DeleteContact implements the EPP <delete> command for contact objects.
// RFC 5733 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.2
//
// Fails with result code 2305 if the contact is linked to any object — the
// caller must remove all references first.
func (c *Client) DeleteContact(ctx context.Context, contact *frames.ContactDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// TransferContact implements the EPP <transfer> command for contact objects.
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
//
// Note: not all registries support contact transfers; .id (PANDI) historically
// treats contacts as registry-managed objects.
func (c *Client) TransferContact(ctx context.Context, contact *frames.ContactTransferType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}
