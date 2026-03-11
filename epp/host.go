package epp

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/frames"
)

func (c *Client) CheckHost(ctx context.Context, host *frames.HostCheckType) ([]byte, error) {
	if host == nil {
		return nil, fmt.Errorf("host cannot be nil")
	}
	encoded, err := Encode(host, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encoded)
}

func (c *Client) InfoHost(ctx context.Context, host *frames.HostInfoType) ([]byte, error) {
	if host == nil {
		return nil, fmt.Errorf("host cannot be nil")
	}
	encode, err := Encode(host, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) CreateHost(ctx context.Context, host *frames.HostCreateType) ([]byte, error) {
	if host == nil {
		return nil, fmt.Errorf("host cannot be nil")
	}
	encode, err := Encode(host, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) UpdateHost(ctx context.Context, host *frames.HostUpdateType) ([]byte, error) {
	if host == nil {
		return nil, fmt.Errorf("host cannot be nil")
	}
	encode, err := Encode(host, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}

func (c *Client) DeleteHost(ctx context.Context, host *frames.HostDeleteType) ([]byte, error) {
	if host == nil {
		return nil, fmt.Errorf("host cannot be nil")
	}
	encode, err := Encode(host, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}
