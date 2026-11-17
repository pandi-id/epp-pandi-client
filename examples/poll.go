package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// PollRequest dequeues the next pending message from the server message queue.
// RFC 5730 Section 2.9.2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.3
//
// Result code 1301 means a message was returned; 1300 means the queue is empty.
// After processing a message, call PollAck to acknowledge and dequeue it.
func PollRequest(client *epp.Client) error {
	cmd := &frames.Poll{
		Poll: frames.PollCommand{
			Operation: frames.PollOperationRequest,
		},
	}

	raw, err := client.Poll(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("poll request: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainTransferDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	if resp.Result[0].Code == 1301 && resp.MessageQ != nil {
		q := resp.MessageQ
		fmt.Printf("Queue:   count=%d id=%s\n", q.Count, q.ID)
		if q.QueueDate != nil {
			fmt.Printf("Date:    %s\n", q.QueueDate.Format("2006-01-02T15:04:05Z"))
		}
		fmt.Printf("Message: %s\n", q.Message)

		// If the message contains transfer data, display it.
		if d, ok := resp.ResultData.(*frames.DomainTransferDataType); ok && d.TransferData.Name != "" {
			td := d.TransferData
			fmt.Printf("Transfer: %s  status=%s\n", td.Name, td.TransferStatus)
		}

		fmt.Printf("\nAcknowledge with: PollAck(client, %q)\n", q.ID)
	}
	return nil
}

// PollAck acknowledges (dequeues) a specific message by its ID.
// RFC 5730 Section 2.9.2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.3
func PollAck(client *epp.Client, messageID string) error {
	cmd := &frames.Poll{
		Poll: frames.PollCommand{
			Operation: frames.PollOperationAcknowledge,
			MessageID: &messageID,
		},
	}

	raw, err := client.Poll(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("poll ack: %w", err)
	}

	var resp frames.Response
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	if resp.MessageQ != nil {
		fmt.Printf("Remaining in queue: %d\n", resp.MessageQ.Count)
	}
	return nil
}
