package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckContact queries availability of one or more contact identifiers.
//
// RFC 5733 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.1
//
// Wire format
//
//   <command>
//     <check>
//       <contact:check xmlns:contact="urn:ietf:params:xml:ns:contact-1.0">
//         <contact:id>example-001</contact:id>
//         <contact:id>example-002</contact:id>
//       </contact:check>
//     </check>
//   </command>
//
// A contact ID is treated as "available" if it can be used in a subsequent
// <create> command. Reasons for unavailability include:
//
//   "In use"     — another contact has the same ID
//   "Reserved"   — registry policy reserves the ID
//   "Invalid"    — ID violates the registry's syntactic rules
func CheckContact(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.ContactCheckType{}
	frame.SetMultiContact([]string{"hello", "ayam-goreng", "example-123456"})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CheckContact(ctx, frame)
	if err != nil {
		fmt.Printf("CheckContact transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.ContactCheckDataType{}, nil)
	if err != nil {
		fmt.Printf("CheckContact error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	checkData := resp.ResultData.(*frames.ContactCheckDataType).CheckData.Name
	fmt.Println("Availability:")
	for _, cd := range checkData {
		status := "AVAILABLE"
		if !cd.Name.Available {
			status = "TAKEN"
		}
		line := fmt.Sprintf("  %-25s %s", cd.Name.Value, status)
		if cd.Reason != "" {
			line += " — " + cd.Reason
		}
		fmt.Println(line)
	}
}
