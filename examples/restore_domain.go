package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// ───────────────────────────────────────────────────────────────────────────────
// RFC 3915 Redemption Grace Period (RGP) restore is a two-step protocol:
//
//   Step 1: RestoreDomain        — submit a restore request (op="request")
//                                  The domain moves from "redemptionPeriod"
//                                  to "pendingRestore" rgpStatus.
//
//   Step 2: RestoreReportDomain  — submit the restore report (op="report")
//                                  within 5 calendar days. Contains pre/post
//                                  WHOIS snapshots, restore reason, and the
//                                  two attestation statements mandated by
//                                  RFC 3915 §3.2.2.
//
// If step 2 is not submitted within the window the registry rolls the
// domain back to redemptionPeriod (or pendingDelete, depending on policy).
// ───────────────────────────────────────────────────────────────────────────────

// RestoreDomain submits the RGP restore request (step 1 of 2).
//
// RFC 3915 Section 3.1: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.1
//
// Common errors
//
//	2304 Object status prohibits — domain is not in redemptionPeriod
//	2105 Object is not eligible  — outside the restore window
func RestoreDomain(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainRestoreType{}
	frame.SetDomain("example.id")
	frame.Extension = &frames.RgpUpdateType{
		Rgp: frames.RgpType{
			Restore: frames.Restore{Op: frames.RestoreOpRequest},
		},
	}

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.RestoreDomain(ctx, frame)
	if err != nil {
		fmt.Printf("RestoreDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("RestoreDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	fmt.Println("Restore request acknowledged.")
	fmt.Println("↳ Domain status is now 'pendingRestore'. You have 5 days to submit")
	fmt.Println("  the restore report via RestoreReportDomain (RFC 3915 §3.2).")
}

// RestoreReportDomain submits the RGP restore report (step 2 of 2).
//
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
//
// The report is a multi-field justification block:
//
//   preData       — WHOIS-style snapshot of the domain BEFORE deletion
//   postData      — WHOIS-style snapshot AFTER restoration
//   delTime       — UTC timestamp of the original delete
//   resTime       — UTC timestamp of the restore request (step 1)
//   resReason     — free-text explanation of why restore is being requested
//   statements    — at least one boilerplate attestation; RFC 3915 §3.2.2
//                   shows the recommended two-statement pattern (registrar
//                   did not delete-to-restore as a sales trick, and report
//                   contents are accurate)
//   other         — optional free-text notes
//
// The server uses the snapshots to verify integrity and audit the operation.
func RestoreReportDomain(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainRestoreReportType{}
	frame.SetDomain("example.id")
	frame.Extension = &frames.RgpReportExtension{
		Rgp: frames.RgpReportUpdateType{
			Restore: frames.RgpRestoreReport{
				Op: frames.RestoreOpReport,
				PreData: "Domain Name: EXAMPLE.ID\r\n" +
					"Registrar: PT Example Registrar\r\n" +
					"Creation Date: 2024-01-15T10:00:00.0Z\r\n" +
					"Expiry Date: 2026-01-15T10:00:00.0Z",
				PostData: "Domain Name: EXAMPLE.ID\r\n" +
					"Registrar: PT Example Registrar\r\n" +
					"Creation Date: 2024-01-15T10:00:00.0Z\r\n" +
					"Expiry Date: 2027-01-15T10:00:00.0Z",
				DeleteTime:    "2026-04-01T10:00:00.0Z",
				RestoreTime:   "2026-04-05T10:00:00.0Z",
				RestoreReason: "Domain was inadvertently deleted by registrar staff.",
				Statements: []string{
					"This registrar has not restored the registered name in order to assume control of " +
						"a domain that had been registered by another party.",
					"The information in this report is true to the best of our knowledge and the " +
						"registrar has verified the registrant's restoration consent.",
				},
			},
		},
	}

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.RestoreReportDomain(ctx, frame)
	if err != nil {
		fmt.Printf("RestoreReportDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("RestoreReportDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	fmt.Println("Restore report accepted. Domain is now active again.")
}
