package epp

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/frames"
)

func (c *Client) CheckContact(ctx context.Context, contact *frames.ContactCheckType) ([]byte, error) {
	if contact == nil {
		return nil, fmt.Errorf("contact cannot be nil")
	}
	encoded, err := Encode(contact, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encoded)
}

func (c *Client) InfoContact(ctx context.Context, contact *frames.ContactInfoType) ([]byte, error) {
	if contact == nil {
		return nil, fmt.Errorf("contact cannot be nil")
	}
	encoded, err := Encode(contact, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encoded)
}

func (c *Client) CreateContact(ctx context.Context, contact *frames.ContactCreateType) ([]byte, error) {
	if contact == nil {
		return nil, fmt.Errorf("contact cannot be nil")
	}
	encode, err := Encode(contact, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) UpdateContact(ctx context.Context, contact *frames.ContactUpdateType) ([]byte, error) {
	if contact == nil {
		return nil, fmt.Errorf("contact cannot be nil")
	}
	encode, err := Encode(contact, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) DeleteContact(ctx context.Context, contact *frames.ContactDeleteType) ([]byte, error) {
	if contact == nil {
		return nil, fmt.Errorf("contact cannot be nil")
	}
	encode, err := Encode(contact, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) TransferContact(ctx context.Context, contact *frames.ContactTransferType) ([]byte, error) {
	if contact == nil {
		return nil, fmt.Errorf("contact cannot be nil")
	}
	encode, err := Encode(contact, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}
