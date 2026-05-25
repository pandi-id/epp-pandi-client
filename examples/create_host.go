package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CreateHost registers a new host (nameserver) object.
//
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
//
// Bailiwick rules
//
// "In-bailiwick" hosts are hosts whose names fall under a zone the registry
// operates (e.g. ns1.example.id for PANDI). They MUST include at least one
// glue IP address — without it the parent zone delegation would be unresolvable.
//
// "Out-of-bailiwick" hosts (e.g. ns1.someoneelse.com) MUST NOT include any
// glue addresses — the parent zone for their name is authoritative for the
// glue, not this registry. Sending addresses for an out-of-bailiwick host
// returns 2005 (parameter value syntax error) or 2306 (policy error).
//
// IP versions
//
// Use frames.HostIPv4 for A glue and frames.HostIPv6 for AAAA glue. Both
// can coexist on the same host.
//
// Common errors
//
//	2302 Object exists                 — name already registered
//	2005 Parameter value syntax error  — invalid IP literal or wrong version
//	2306 Parameter value policy error  — bailiwick violation or reserved name
func CreateHost(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.HostCreateType{}
	frame.SetHost("ns3.bejak.id")
	frame.AddAddr(frames.HostAddress{Address: "45.10.10.100", IP: frames.HostIPv4})
	frame.AddAddr(frames.HostAddress{Address: "2001:db8:85a3::8a2e:370:7334", IP: frames.HostIPv6})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CreateHost(ctx, frame)
	if err != nil {
		fmt.Printf("CreateHost transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.HostCreateDataType{}, nil)
	if err != nil {
		fmt.Printf("CreateHost error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	data := resp.ResultData.(*frames.HostCreateDataType).CreateData
	fmt.Println("Host Created:")
	fmt.Printf("  Name    : %s\n", data.Name)
	fmt.Printf("  Created : %s\n", formatTime(data.CreateDate))
}
