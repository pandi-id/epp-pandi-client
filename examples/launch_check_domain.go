package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// LaunchCheckDomain demonstrates a domain claims check during the launch claims phase.
// RFC 8334 Section 3.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.1
//
// The registry returns a claimKey for each domain that has a TMCH claim.
// The registrar must present the claims notice to the registrant before proceeding.
func LaunchCheckDomain() {
	domainFrame := frames.DomainCheckType{}
	domainFrame.SetMultiDomain([]string{"example.id", "claimed-brand.id"})

	launchExt := frames.LaunchCheckExtensionType{
		Check: frames.LaunchCheck{
			Type:  "claims",
			Phase: "claims",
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

	resCheck, err := client.CheckDomain(context.Background(), &domainFrame)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(resCheck))

	response := frames.Response{}
	if err := xml.Unmarshal(resCheck, &response); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Code", response.Result[0].Code)
	fmt.Println("Message", response.Result[0].Message)
}
