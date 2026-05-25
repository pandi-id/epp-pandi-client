package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// LaunchCheckDomain performs a TMCH claims check during a launch phase.
//
// RFC 8334 Section 3.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.1
//
// During the claims phase of a new-TLD or registry-namespace launch, every
// candidate registration MUST be checked against the Trademark
// Clearinghouse (TMCH). The server returns:
//
//   <launch:cd>
//     <launch:name exists="1|0">domain.tld</launch:name>
//     <launch:claimKey validatorID="tmch">...key...</launch:claimKey>
//   </launch:cd>
//
// For each domain with exists="1" the client:
//
//   1. Uses the claimKey to fetch the full Claims Notice from the TMCH
//      Claims Service (https://tmchservices.icann.org/);
//   2. Presents the notice to the registrant and records explicit
//      acceptance (acceptedDate);
//   3. Sends a launch-claims create command (CreateDomainLaunchClaims)
//      that includes the noticeID, notAfter, and acceptedDate.
//
// The two-step flow (check → notice → consent → create) is mandatory under
// ICANN's Trademark Claims policy.
func LaunchCheckDomain(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	// The launch extension carries type="claims" and the claims phase name.
	// Without this extension the server would treat the call as a regular
	// availability check.
	frame := &frames.DomainCheckType{}
	frame.SetMultiDomain([]string{"example.id", "my-brand.id"})
	frame.SetExtension(frames.LaunchCheckExtensionType{
		Check: frames.LaunchCheck{
			Type:  "claims",
			Phase: "claims",
		},
	})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CheckDomain(ctx, frame)
	if err != nil {
		fmt.Printf("LaunchCheckDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	// Both resData (availability) and extension (claims) are typed.
	resp, err := parseResponse(raw,
		&frames.DomainChekDataType{},
		&frames.LaunchCheckDataType{},
	)
	if err != nil {
		fmt.Printf("LaunchCheckDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result + extension data ─────────────────────────
	avail := resp.ResultData.(*frames.DomainChekDataType).CheckData
	fmt.Println("Availability (standard check):")
	for _, cd := range avail.CheckDomain {
		status := "AVAILABLE"
		if !cd.Name.Available {
			status = "TAKEN"
		}
		fmt.Printf("  %-30s %s\n", cd.Name.Value, status)
	}

	ext, ok := resp.Extension.(*frames.LaunchCheckDataType)
	if !ok {
		return
	}
	checkData := ext.CheckData
	fmt.Printf("Claims check (phase: %s):\n", checkData.Phase.Name)
	for _, cd := range checkData.CD {
		if cd.Name.Exists && cd.ClaimKey != nil {
			fmt.Printf("  %-30s CLAIM exists — key=%s", cd.Name.Value, cd.ClaimKey.Value)
			if cd.ClaimKey.ValidatorID != "" {
				fmt.Printf(" (validator: %s)", cd.ClaimKey.ValidatorID)
			}
			fmt.Println()
		} else {
			fmt.Printf("  %-30s no claim\n", cd.Name.Value)
		}
	}
	fmt.Println("↳ For domains with a claim, fetch the notice from TMCH and capture")
	fmt.Println("  registrant acceptance, then register via CreateDomainLaunchClaims.")
}
