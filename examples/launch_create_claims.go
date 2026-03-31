package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// LaunchCreateClaimsDomain demonstrates domain creation during the claims launch phase.
// RFC 8334 Section 3.3.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// Before calling this function the registrar must:
//  1. Perform a claims check (LaunchCheckDomain) to get the claimKey.
//  2. Look up the TMCH claims notice using the claimKey via the TMCH lookup service.
//  3. Present the claims notice to the registrant.
//  4. Record the noticeID, expiry (notAfter), and the timestamp the registrant accepted.
func LaunchCreateClaimsDomain() {
	domainFrame := frames.DomainCreateType{}
	domainFrame.SetDomain("claimed-brand.id")
	domainFrame.SetPeriod(frames.Period{Value: 1, Unit: "y"})
	domainFrame.SetRegistrant("contact123")
	domainFrame.AddContact(frames.Contact{Name: "contact123", Type: "admin"})
	domainFrame.AddContact(frames.Contact{Name: "contact123", Type: "tech"})
	domainFrame.AddContact(frames.Contact{Name: "contact123", Type: "billing"})
	domainFrame.SetAuthInfo("pandi123")
	domainFrame.AddAddr("ns1.example.id")
	domainFrame.AddAddr("ns2.example.id")

	launchExt := frames.LaunchExtensionCreateClaimsType{
		Create: frames.LaunchCreateClaims{
			Phase: frames.LaunchPhase{Name: "claims"},
			Notices: []frames.LaunchNotice{
				{
					// noticeID obtained from TMCH claims lookup service
					NoticeID: "370d0b7c9223372036854775807",
					// expiry of the notice from the lookup response (RFC 3339)
					NotAfter: "2026-04-01T00:00:00.0Z",
					// timestamp when the registrant accepted the notice (RFC 3339)
					AcceptedDate: "2026-03-31T10:00:00.0Z",
				},
			},
		},
	}
	domainFrame.SetExtension(launchExt)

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

	resCreate, err := client.CreateDomain(context.Background(), &domainFrame)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(resCreate))

	response := frames.Response{
		ResultData: &frames.DomainCreateDataType{},
	}
	if err := xml.Unmarshal(resCreate, &response); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Code", response.Result[0].Code)
	fmt.Println("Message", response.Result[0].Message)
	createData := response.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Println("Domain", createData.Name)
	fmt.Println("Create date", createData.CreateDate)
	fmt.Println("Expire date", createData.ExpireDate)
}
