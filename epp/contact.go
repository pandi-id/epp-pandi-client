package epp

import (
	"context"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckContact checks the availability of one or more contact IDs.
func (c *Client) CheckContact(ctx context.Context, contact *frames.ContactCheckType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// InfoContact retrieves detailed information about a contact including postal address, email, and phone.
func (c *Client) InfoContact(ctx context.Context, contact *frames.ContactInfoType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// CreateContact creates a new contact object with the specified details.
func (c *Client) CreateContact(ctx context.Context, contact *frames.ContactCreateType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// UpdateContact modifies contact information such as address, email, or phone.
func (c *Client) UpdateContact(ctx context.Context, contact *frames.ContactUpdateType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// DeleteContact removes a contact object from the registry.
func (c *Client) DeleteContact(ctx context.Context, contact *frames.ContactDeleteType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}

// TransferContact initiates, queries, approves, rejects, or cancels a contact transfer.
func (c *Client) TransferContact(ctx context.Context, contact *frames.ContactTransferType) ([]byte, error) {
	return c.sendCommand(ctx, contact, "contact")
}
