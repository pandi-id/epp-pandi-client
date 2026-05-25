package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckDomain queries availability for one or more domain names.
//
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
//
// Wire format
//
//   <command>
//     <check>
//       <domain:check xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
//         <domain:name>example.id</domain:name>
//         <domain:name>taken.id</domain:name>
//       </domain:check>
//     </check>
//   </command>
//
// Response data
//
// Per-name <domain:cd> entries carry avail="1|0" plus an optional <reason>
// when the name is unavailable. Registries typically allow batches of up to
// 15 names per check.
func CheckDomain(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainCheckType{}
	frame.SetMultiDomain([]string{"example.id", "taken.id", "available.id"})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CheckDomain(ctx, frame)
	if err != nil {
		fmt.Printf("CheckDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.DomainChekDataType{}, nil)
	if err != nil {
		fmt.Printf("CheckDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	data := resp.ResultData.(*frames.DomainChekDataType).CheckData
	fmt.Println("Availability:")
	for _, cd := range data.CheckDomain {
		status := "AVAILABLE"
		if !cd.Name.Available {
			status = "TAKEN"
		}
		line := fmt.Sprintf("  %-30s %s", cd.Name.Value, status)
		if cd.Reason != "" {
			line += " — " + cd.Reason
		}
		fmt.Println(line)
	}
}
