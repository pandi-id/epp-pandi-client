package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// ───────────────────────────────────────────────────────────────────────────────
// The EPP message queue (RFC 5730 §2.9.2.3) is the server's way of pushing
// asynchronous events to the client: transfer notifications, registrar
// status changes, expiry reminders, etc.
//
// The client interacts with the queue in two operations:
//
//   <poll op="req">
//       Retrieve the next pending message. Result code 1301 carries the
//       message envelope in <msgQ> and the typed payload in <resData>.
//       Result code 1300 means the queue is empty.
//
//   <poll op="ack" msgID="N">
//       Acknowledge and remove a previously-retrieved message. Result code
//       1000 with <msgQ count="X"> indicates how many messages remain.
//
// A typical drain loop calls req in a loop; for each 1301 response it
// processes <resData> then calls ack with the msgID, stopping when 1300 is
// returned.
// ───────────────────────────────────────────────────────────────────────────────

// PollRequest dequeues the next pending server-pushed message.
//
// RFC 5730 Section 2.9.2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.3
//
// The result data destination is set to DomainTransferDataType as that is
// the most common PANDI poll payload. To handle other message types — such
// as DomainRenewDataType for auto-renew notifications — replace the
// destination and switch on the parsed payload shape.
func PollRequest(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.Poll{
		Poll: frames.PollCommand{
			Operation: frames.PollOperationRequest,
		},
	}

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.Poll(ctx, frame)
	if err != nil {
		fmt.Printf("PollRequest transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	// Note: code 1300 (empty queue) and 1301 (message ready) are both success
	// codes (1xxx), so parseResponse returns nil error in both cases. The
	// distinction is made by inspecting resp.Result[0].Code below.
	resp, err := parseResponse(raw, &frames.DomainTransferDataType{}, nil)
	if err != nil {
		fmt.Printf("PollRequest error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	if resp.Result[0].Code == 1300 {
		fmt.Println("Queue is empty — no pending messages.")
		return
	}

	if resp.Result[0].Code != 1301 || resp.MessageQ == nil {
		// Unexpected — RFC says only 1300/1301 are valid for poll-req.
		fmt.Println("Unexpected poll response shape.")
		return
	}

	q := resp.MessageQ
	fmt.Println("Message Envelope:")
	fmt.Printf("  Message ID    : %s\n", q.ID)
	fmt.Printf("  Queue Size    : %d\n", q.Count)
	if q.QueueDate != nil {
		fmt.Printf("  Queued        : %s\n", formatTimePtr(q.QueueDate))
	}
	if q.Message != "" {
		fmt.Printf("  Description   : %s\n", q.Message)
	}

	if d, ok := resp.ResultData.(*frames.DomainTransferDataType); ok && d.TransferData.Name != "" {
		td := d.TransferData
		fmt.Println("Payload (domain transfer notification):")
		fmt.Printf("  Domain        : %s\n", td.Name)
		fmt.Printf("  Status        : %s\n", td.TransferStatus)
		fmt.Printf("  Requesting ID : %s @ %s\n", td.RequestingID, td.RequestingDate)
		fmt.Printf("  Acting ID     : %s @ %s\n", td.ActingID, td.ActingDate)
		if td.ExpireDate != "" {
			fmt.Printf("  New Expiry    : %s\n", td.ExpireDate)
		}
	}

	fmt.Printf("\n↳ Acknowledge with: examples.PollAck(client, %q)\n", q.ID)
}

// PollAck acknowledges and removes a previously-retrieved message.
//
// RFC 5730 Section 2.9.2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.3
//
// messageID is the value of the <msgQ id="..."> attribute from the
// preceding poll-req response. After a successful ack the server returns
// result code 1000 along with the new queue depth in <msgQ count="...">.
func PollAck(client *epp.Client, messageID string) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.Poll{
		Poll: frames.PollCommand{
			Operation: frames.PollOperationAcknowledge,
			MessageID: &messageID,
		},
	}

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.Poll(ctx, frame)
	if err != nil {
		fmt.Printf("PollAck transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("PollAck error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	if resp.MessageQ != nil {
		fmt.Printf("Queue Remaining: %d message(s)\n", resp.MessageQ.Count)
	} else {
		fmt.Println("Queue Remaining: 0 messages")
	}
}
