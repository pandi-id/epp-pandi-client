package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// LaunchCreateSunriseDomain demonstrates domain creation during the sunrise launch phase.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// The registrar provides a base64-encoded Signed Mark Data (SMD) file to prove
// trademark eligibility. The registry validates the SMD before activating the domain.
func LaunchCreateSunriseDomain() {
	domainFrame := frames.DomainCreateType{}
	domainFrame.SetDomain("my-brand.id")
	domainFrame.SetPeriod(frames.Period{Value: 1, Unit: "y"})
	domainFrame.SetRegistrant("contact123")
	domainFrame.AddContact(frames.Contact{Name: "contact123", Type: "admin"})
	domainFrame.AddContact(frames.Contact{Name: "contact123", Type: "tech"})
	domainFrame.AddContact(frames.Contact{Name: "contact123", Type: "billing"})
	domainFrame.SetAuthInfo("pandi123")
	domainFrame.AddAddr("ns1.example.id")
	domainFrame.AddAddr("ns2.example.id")

	// base64-encoded SMD file content from the TMCH
	const smdBase64 = "MIIEuTCCA6GgAwIBAgIBBjANBgkqhkiG9w0BAQsFADBvMQswCQYDVQQGEwJVUzEN..."

	launchExt := frames.LaunchExtensionCreateSunriseType{
		Create: frames.LaunchCreateSunrise{
			Phase:      frames.LaunchPhase{Name: "sunrise"},
			SignedMark: smdBase64,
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
