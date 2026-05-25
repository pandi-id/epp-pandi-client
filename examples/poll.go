package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// PollRequest dequeues the next pending message from the server message queue.
// RFC 5730 Section 2.9.2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.3
//
// Result code 1301 means a message was returned; 1300 means the queue is empty.
// The ResultData is set to DomainTransferDataType as the most common poll payload;
// adapt it to DomainRenewDataType, ContactTransferDataType, etc. for other message types.
// After processing a message, call PollAck to acknowledge and dequeue it.
func PollRequest(client *epp.Client) {
	frame := &frames.Poll{
		Poll: frames.PollCommand{
			Operation: frames.PollOperationRequest,
		},
	}

	raw, err := client.Poll(context.Background(), frame)
	if err != nil {
		fmt.Printf("PollRequest error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainTransferDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	if resp.Result[0].Code == 1301 && resp.MessageQ != nil {
		q := resp.MessageQ
		fmt.Printf("Queue Count    : %d\n", q.Count)
		fmt.Printf("Message ID     : %s\n", q.ID)
		if q.QueueDate != nil {
			fmt.Printf("Queue Date     : %s\n", q.QueueDate.Format("2006-01-02T15:04:05Z"))
		}
		fmt.Printf("Message        : %s\n", q.Message)

		// Display transfer data if this poll message is a domain transfer notification.
		if d, ok := resp.ResultData.(*frames.DomainTransferDataType); ok && d.TransferData.Name != "" {
			td := d.TransferData
			fmt.Printf("Domain Name    : %s\n", td.Name)
			fmt.Printf("Transfer Status: %s\n", td.TransferStatus)
			fmt.Printf("Requesting ID  : %s\n", td.RequestingID)
			fmt.Printf("Requesting Date: %s\n", td.RequestingDate)
			fmt.Printf("Acting ID      : %s\n", td.ActingID)
			fmt.Printf("Acting Date    : %s\n", td.ActingDate)
			if td.ExpireDate != "" {
				fmt.Printf("Expire Date    : %s\n", td.ExpireDate)
			}
		}

		fmt.Printf("\nAcknowledge with: PollAck(client, %q)\n", q.ID)
	}
}

// PollAck acknowledges (dequeues) a specific message by its ID.
// RFC 5730 Section 2.9.2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.3
func PollAck(client *epp.Client, messageID string) {
	frame := &frames.Poll{
		Poll: frames.PollCommand{
			Operation: frames.PollOperationAcknowledge,
			MessageID: &messageID,
		},
	}

	raw, err := client.Poll(context.Background(), frame)
	if err != nil {
		fmt.Printf("PollAck error: %v\n", err)
		return
	}

	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)
	if resp.MessageQ != nil {
		fmt.Printf("Remaining      : %d messages in queue\n", resp.MessageQ.Count)
	}
}
