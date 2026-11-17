package epp

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// Poll implements the EPP <poll> command for the service message queue.
// RFC 5730 Section 2.9.2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.3
//
// op="req" dequeues the next message (result 1301 with <msgQ>, or 1300 when
// the queue is empty). op="ack" with msgID acknowledges and removes it.
func (c *Client) Poll(ctx context.Context, data *frames.Poll) ([]byte, error) {
	if data == nil {
		return nil, fmt.Errorf("poll command cannot be nil")
	}
	switch data.Poll.Operation {
	case frames.PollOperationRequest:
	case frames.PollOperationAcknowledge:
		if data.Poll.MessageID == nil || *data.Poll.MessageID == "" {
			return nil, fmt.Errorf("poll ack requires msgID (RFC 5730 Section 2.9.2.3)")
		}
	default:
		return nil, fmt.Errorf("poll op must be %q or %q, got %q", frames.PollOperationRequest, frames.PollOperationAcknowledge, data.Poll.Operation)
	}
	return c.sendCommand(ctx, data, "poll")
}
