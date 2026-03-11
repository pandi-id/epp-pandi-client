package epp

import (
	"context"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// Poll retrieves or acknowledges pending messages from the registry message queue.
// Use Op="req" to request messages, Op="ack" with msgID to acknowledge messages.
func (c *Client) Poll(ctx context.Context, data *frames.Poll) ([]byte, error) {
	return c.sendCommand(ctx, data, "data")
}
