package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// DeleteContact permanently removes a contact object.
//
// RFC 5733 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.2
//
// Linkage check
//
// A contact cannot be deleted while it is associated with any domain
// (registrant, admin, tech, or billing). The server returns:
//
//	2305 Object association prohibits operation
//
// To delete a contact the caller must first:
//
//   1. Run InfoContact to confirm status "linked" is NOT set, or
//   2. Update every domain that references this contact to point at a
//      replacement contact, then retry the delete.
func DeleteContact(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.ContactDeleteType{}
	frame.SetContactID("example-123456")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.DeleteContact(ctx, frame)
	if err != nil {
		fmt.Printf("DeleteContact transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("DeleteContact error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)
	fmt.Println("Contact deleted successfully.")
}
