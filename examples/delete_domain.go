package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// DeleteDomain requests deletion of a domain.
//
// RFC 5731 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.2
// RFC 3915 (Redemption Grace Period): https://www.rfc-editor.org/rfc/rfc3915.html
//
// Lifecycle
//
// On most gTLDs and the .id ccTLD, a delete does NOT immediately purge the
// domain. Instead the registry transitions it through:
//
//   pendingDelete       — server-side flag set immediately
//   redemptionPeriod    — 30 days during which the original registrar may
//                         restore the domain via RestoreDomain (RFC 3915 §3.1)
//   pendingDelete (purge phase) — final 5 days before the domain is removed
//
// During redemptionPeriod the domain is fully removed from DNS but the
// registry record is retained. Use RestoreDomain followed by
// RestoreReportDomain to recover the domain within this window.
//
// Common errors
//
//	2304 Object status prohibits operation — e.g. clientDeleteProhibited set
//	2305 Object association prohibits      — linked subordinate hosts exist
func DeleteDomain(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainDeleteType{}
	frame.SetDomain("example.id")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.DeleteDomain(ctx, frame)
	if err != nil {
		fmt.Printf("DeleteDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	// Delete returns the standard <result> only.
	// Result code 1001 means the action is pending (typical for ccTLDs that
	// move the domain to pendingDelete asynchronously).
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("DeleteDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	switch resp.Result[0].Code {
	case 1000:
		fmt.Println("Domain deleted immediately.")
	case 1001:
		fmt.Println("Delete acknowledged — domain is moving to pendingDelete / redemptionPeriod.")
		fmt.Println("Use RestoreDomain within ~30 days to recover, then RestoreReportDomain within 5 days of the request.")
	}
}
