package epp

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/frames"
)

func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error) {
	if domain == nil {
		return nil, fmt.Errorf("domain cannot be nil")
	}
	encoded, err := Encode(domain, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encoded)
}

func (c *Client) InfoDomain(ctx context.Context, domain *frames.DomainInfoType) ([]byte, error) {
	if domain == nil {
		return nil, fmt.Errorf("domain cannot be nil")
	}
	encode, err := Encode(domain, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) CreateDomain(ctx context.Context, domain *frames.DomainCreateType) ([]byte, error) {
	if domain == nil {
		return nil, fmt.Errorf("domain cannot be nil")
	}
	encode, err := Encode(domain, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) UpdateDomain(ctx context.Context, domain *frames.DomainUpdateType) ([]byte, error) {
	if domain == nil {
		return nil, fmt.Errorf("domain cannot be nil")
	}
	encode, err := Encode(domain, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) RenewDomain(ctx context.Context, domain *frames.DomainRenewType) ([]byte, error) {
	if domain == nil {
		return nil, fmt.Errorf("domain cannot be nil")
	}
	encode, err := Encode(domain, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) DeleteDomain(ctx context.Context, domain *frames.DomainDeleteType) ([]byte, error) {
	if domain == nil {
		return nil, fmt.Errorf("domain cannot be nil")
	}
	encode, err := Encode(domain, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) TransferDomain(ctx context.Context, domain *frames.DomainTransferTypeCommand) ([]byte, error) {
	if domain == nil {
		return nil, fmt.Errorf("domain cannot be nil")
	}
	encode, err := Encode(domain, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) RestoreDomain(ctx context.Context, domain *frames.DomainRestoreType) ([]byte, error) {
	if domain == nil {
		return nil, fmt.Errorf("domain cannot be nil")
	}
	encode, err := Encode(domain, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}
