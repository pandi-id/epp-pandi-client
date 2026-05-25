package epp

import (
	"context"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// Poll implements the EPP <poll> command for the server message queue.
// RFC 5730 Section 2.9.2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.3
//
// Use op="req" to fetch the next queued message; the server returns the
// message payload with result code 1301 ("ack to dequeue"). The client must
// then call Poll again with op="ack" and the returned msgID to remove the
// message from the queue.
//
// When the queue is empty the server returns result code 1300 with no msgQ.
func (c *Client) Poll(ctx context.Context, poll *frames.Poll) ([]byte, error) {
	return c.sendCommand(ctx, poll, "poll")
}
