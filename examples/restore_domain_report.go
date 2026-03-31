package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// RestoreReportDomain demonstrates submitting an RGP restore report (step 2).
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
//
// This must be called after RestoreDomain (step 1) has been accepted by the registry
// and the domain is in pendingRestore status. The report must be submitted within
// the five-day restore period and include pre/post WHOIS snapshots.
func RestoreReportDomain() {
	domainFrame := frames.DomainRestoreReportType{}
	domainFrame.SetDomain("bejo1.my.id")
	domainFrame.Extension = &frames.RgpReportExtension{
		Rgp: frames.RgpReportUpdateType{
			Restore: frames.RgpRestoreReport{
				Op: "report",
				// WHOIS data snapshot before the domain was deleted
				PreData: "Domain Name: BEJO1.MY.ID\r\nRegistrar: PT Example Registrar\r\n" +
					"Creation Date: 2024-01-15T10:00:00.0Z\r\nExpiry Date: 2025-01-15T10:00:00.0Z",
				// WHOIS data snapshot after restoration
				PostData: "Domain Name: BEJO1.MY.ID\r\nRegistrar: PT Example Registrar\r\n" +
					"Creation Date: 2024-01-15T10:00:00.0Z\r\nExpiry Date: 2025-01-15T10:00:00.0Z",
				// Timestamp when the domain was deleted (RFC 3339)
				DeleteTime: "2026-03-20T10:00:00.0Z",
				// Timestamp when the restore request (step 1) was submitted (RFC 3339)
				RestoreTime: "2026-03-25T10:00:00.0Z",
				// Reason for restoration
				RestoreReason: "Domain was inadvertently deleted by registrar staff.",
				// At least one statement must be provided (RFC 3915 Section 3.2)
				Statements: []string{
					"The information in this report is true and accurate.",
					"The registrar has verified the registrant's identity and consent.",
				},
			},
		},
	}

	encoded, err := epp.Encode(domainFrame, epp.ClientXMLAttributes())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(encoded))

	client, err := Login()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer client.Conn.Close()

	resReport, err := client.RestoreReportDomain(context.Background(), &domainFrame)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(resReport))

	response := frames.Response{}
	if err := xml.Unmarshal(resReport, &response); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Code", response.Result[0].Code)
	fmt.Println("Message", response.Result[0].Message)
}
