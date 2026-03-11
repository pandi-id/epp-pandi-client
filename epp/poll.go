package epp

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/frames"
)

func (c *Client) Poll(ctx context.Context, data *frames.Poll) ([]byte, error) {
	if data == nil {
		return nil, fmt.Errorf("data cannot be nil")
	}
	encode, err := Encode(data, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encode)
}
