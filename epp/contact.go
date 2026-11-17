package epp

import (
	"context"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CheckContact implements the EPP <check> command for contact objects.
// RFC 5733 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.1
//
// Decode the response with frames.ContactCheckDataType.
func (c *Client) CheckContact(ctx context.Context, contact *frames.ContactCheckType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact check")
}

// InfoContact implements the EPP <info> command for contact objects.
// RFC 5733 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.2
//
// Decode the response with frames.ContactInfoDataType. <authInfo> is only
// returned to the sponsoring client or when valid authInfo was supplied.
func (c *Client) InfoContact(ctx context.Context, contact *frames.ContactInfoType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact info")
}

// CreateContact implements the EPP <create> command for contact objects.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
//
// Decode the response with frames.ContactCreateDataType.
func (c *Client) CreateContact(ctx context.Context, contact *frames.ContactCreateType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact create")
}

// UpdateContact implements the EPP <update> command for contact objects.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
func (c *Client) UpdateContact(ctx context.Context, contact *frames.ContactUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact update")
}

// DeleteContact implements the EPP <delete> command for contact objects.
// RFC 5733 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.2
//
// A contact linked to a domain cannot be deleted (result 2305).
func (c *Client) DeleteContact(ctx context.Context, contact *frames.ContactDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact delete")
}

// TransferContact implements the EPP <transfer> command for contact objects.
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
//
// Decode the response with frames.ContactTransferDataType.
func (c *Client) TransferContact(ctx context.Context, contact *frames.ContactTransferType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact transfer")
}
