package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// LaunchCheckDomain performs a claims check during the launch phase.
// RFC 8334 Section 3.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.1
//
// Returns a claimKey for each domain name that has a TMCH trademark claim.
// The registrar must present the claims notice to the registrant before proceeding
// with a claims-phase domain create.
func LaunchCheckDomain(client *epp.Client) error {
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
		return fmt.Errorf("launch check domain: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCheckDataType{}
	resp.Extension = &frames.LaunchCheckDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	ext := resp.Extension.(*frames.LaunchCheckDataType).CheckData
	fmt.Printf("Phase: %s\n", ext.Phase.Name)
	for _, cd := range ext.CD {
		claim := "no claim"
		if cd.Name.Exists {
			claim = fmt.Sprintf("claim key: %s", cd.ClaimKey())
		}
		fmt.Printf("  %-30s %s\n", cd.Name.Value, claim)
	}
	return nil
}
