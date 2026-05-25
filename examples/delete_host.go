package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// DeleteHost permanently removes a host (nameserver) object.
//
// RFC 5732 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.2
//
// Linkage check
//
// A host that is referenced as a nameserver by any domain has the "linked"
// status flag set and cannot be deleted. The server returns:
//
//	2305 Object association prohibits operation
//
// To delete a linked host:
//
//   1. Run InfoHost (or run a registry-side report) to enumerate the
//      domains that reference it;
//   2. For each domain, call UpdateDomain to remove the host from its
//      <domain:ns> list (and add a replacement if needed);
//   3. Retry DeleteHost once the linked flag has cleared.
func DeleteHost(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.HostDeleteType{}
	frame.SetHost("ns3.bejak.id")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.DeleteHost(ctx, frame)
	if err != nil {
		fmt.Printf("DeleteHost transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("DeleteHost error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)
	fmt.Println("Host deleted successfully.")
}
