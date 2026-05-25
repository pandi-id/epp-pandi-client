package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// UpdateHost modifies an existing host: add/remove IP addresses, add/remove
// status flags, and/or rename the host.
//
// RFC 5732 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.5
//
// Three sub-blocks may be present (at least one is required):
//
//   <add>  — add IP addresses or client-side status flags
//   <rem>  — remove IP addresses or client-side status flags
//   <chg>  — rename the host (replace <host:name>)
//
// Renaming a host
//
// ChangeHost rewrites the host's name. This is typically done when a
// nameserver is migrated to a different parent zone or rebranded. All
// domains that reference the host continue to reference it under the new
// name automatically — no per-domain update is needed.
//
// Bailiwick crossing
//
// Renaming a host across the bailiwick boundary (in→out or out→in) requires
// the address list to be valid for the destination side: out-of-bailiwick
// hosts must have NO addresses; in-bailiwick hosts must have at least one.
// The server returns 2306 if the rename would leave the host in an invalid
// state.
func UpdateHost(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.HostUpdateType{}
	frame.SetHost("ns4.bejak.id")

	// Add: new IPv4 glue
	frame.AddAddr(frames.HostAddress{Address: "127.0.0.1", IP: frames.HostIPv4})

	// Remove: stale IPv6 glue
	frame.RemoveAddr(frames.HostAddress{Address: "2001:db8:85a3::8a2e:370:7334", IP: frames.HostIPv6})

	// Add / remove status flags (optional, advisory)
	frame.AddStatus(frames.HostStatus{HostStatusType: frames.HostStatusClientUpdateProhibited})
	frame.RemoveStatus(frames.HostStatus{HostStatusType: frames.HostStatusPendingDelete})

	// Rename the host (chg block)
	frame.ChangeHost("ns1.bejak.id")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.UpdateHost(ctx, frame)
	if err != nil {
		fmt.Printf("UpdateHost transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("UpdateHost error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)
	fmt.Println("Host updated successfully.")
}
