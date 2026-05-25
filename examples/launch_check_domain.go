package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// LaunchCheckDomain performs a claims check during the launch phase.
// RFC 8334 Section 3.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.1
//
// Returns a claimKey for each domain name that has a TMCH trademark claim.
// The registrar must present the claims notice to the registrant before proceeding
// with a claims-phase domain create.
func LaunchCheckDomain(client *epp.Client) {
	frame := &frames.DomainCheckType{}
	frame.SetMultiDomain([]string{"example.id", "my-brand.id"})
	frame.SetExtension(frames.LaunchCheckExtensionType{
		Check: frames.LaunchCheck{
			Type:  "claims",
			Phase: "claims",
		},
	})

	raw, err := client.CheckDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("LaunchCheckDomain error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainChekDataType{},
		Extension:  &frames.LaunchCheckDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	ext := resp.Extension.(*frames.LaunchCheckDataType).CheckData
	fmt.Printf("Launch Phase   : %s\n", ext.Phase.Name)

	for _, cd := range ext.CD {
		if cd.Name.Exists {
			fmt.Printf("  %-30s has claim — key: %s\n", cd.Name.Value, cd.ClaimKey)
		} else {
			fmt.Printf("  %-30s no claim\n", cd.Name.Value)
		}
	}
}
