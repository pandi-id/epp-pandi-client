package examples

import (
	"context"
	"encoding/xml"
	"fmt"
	"log"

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
	cmd := &frames.DomainCheckType{}
	cmd.SetMultiDomain([]string{"example.id", "my-brand.id"})
	cmd.SetExtension(frames.LaunchCheckExtensionType{
		Check: frames.LaunchCheck{
			Type:  "claims",
			Phase: "claims",
		},
	})

	raw, err := client.CheckDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("launch check domain: %v", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainChekDataType{}
	resp.Extension = &frames.LaunchCheckDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	ext := resp.Extension.(*frames.LaunchCheckDataType).CheckData
	fmt.Printf("Phase: %s\n", ext.Phase.Name)
	for _, cd := range ext.CD {
		claim := "no claim"
		if cd.Name.Exists {
			claim = fmt.Sprintf("claim key: %s", cd.ClaimKey)
		}
		fmt.Printf("  %-30s %s\n", cd.Name.Value, claim)
	}
}
