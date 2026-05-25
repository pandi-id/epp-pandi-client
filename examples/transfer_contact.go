package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// TransferContact initiates a contact transfer to the calling registrar.
//
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
//
// Registry support
//
// Many registries (including PANDI for .id) do NOT permit contact-level
// transfers, treating contacts as either registry-managed or registrar-owned
// with no cross-registrar handoff. When unsupported, the server returns:
//
//	2101 Unimplemented command
//	2306 Parameter value policy error
//
// This example is provided for completeness — verify your target registry's
// policy before integrating it.
func TransferContact(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.ContactTransferType{
		Transfer: frames.ContactTransfer{
			Name: "hello123s",
			AuthInfo: &frames.AuthInfo{
				Password: "pandi123", // contact's current authInfo
			},
		},
	}

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.TransferContact(ctx, frame)
	if err != nil {
		fmt.Printf("TransferContact transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.ContactTransferDataType{}, nil)
	if err != nil {
		fmt.Printf("TransferContact error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	d := resp.ResultData.(*frames.ContactTransferDataType).TransferData
	fmt.Println("Contact Transfer:")
	fmt.Printf("  Contact ID    : %s\n", d.Name)
	fmt.Printf("  Status        : %s\n", d.TransferStatus)
	fmt.Printf("  Requesting ID : %s @ %s\n", d.RequestingID, formatTime(d.RequestingDate))
	fmt.Printf("  Acting ID     : %s @ %s\n", d.ActingID, formatTime(d.ActingDate))
}
