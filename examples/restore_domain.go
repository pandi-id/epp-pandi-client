package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// RestoreDomain submits an RGP restore request (step 1 of 2).
// RFC 3915 Section 3.1: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.1
//
// This is used when a domain is in the redemptionPeriod grace period after deletion.
// After a successful request the domain enters pendingRestore; the registrar then
// has five days to submit a restore report (step 2) via RestoreReportDomain.
func RestoreDomain(client *epp.Client) {
	frame := &frames.DomainRestoreType{}
	frame.SetDomain("example.id")
	frame.Extension = &frames.RgpUpdateType{
		Rgp: frames.RgpType{
			Restore: frames.Restore{Op: frames.RestoreOpRequest},
		},
	}

	raw, err := client.RestoreDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("RestoreDomain error: %v\n", err)
		return
	}

	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)
}

// RestoreReportDomain submits the RGP restore report (step 2 of 2).
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
//
// Must be submitted within five days of the restore request. Requires pre/post WHOIS
// snapshots, delete/restore timestamps, restoration reason, and at least one statement.
func RestoreReportDomain(client *epp.Client) {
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
					"The information in this report is true to the best of our knowledge.",
					"The registrar has verified the registrant identity and restoration consent.",
				},
			},
		},
	}

	raw, err := client.RestoreReportDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("RestoreReportDomain error: %v\n", err)
		return
	}

	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)
}
