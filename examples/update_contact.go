package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// UpdateContact modifies the fields of an existing contact.
//
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
//
// Three sub-blocks may be present (at least one is required):
//
//   <add>  — add client-side status flags
//   <rem>  — remove client-side status flags
//   <chg>  — replace postalInfo, voice, fax, email, authInfo, or disclose
//
// Only the fields named in <chg> are replaced; other fields stay as-is.
// To clear a string field send the empty string. To clear voice/fax send
// an E164Type with an empty Value.
//
// Common errors
//
//	2304 Object status prohibits — clientUpdateProhibited or serverUpdateProhibited set
func UpdateContact(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.ContactUpdateType{}
	frame.SetContactID("example-123456")

	// chg: replace mutable fields
	frame.ChangeVoice(frames.E164Type{Value: "+62.87804650415"})
	frame.ChangeFax(frames.E164Type{Value: "+62.87804650415"})
	frame.ChangeEmail("newemail@example.com")
	frame.ChangeAuthInfo("newpassword123")
	frame.ChangePostalInfo(frames.PostalInfo{
		Name:         "Alfa Code Updated",
		Organization: "PANDI",
		Type:         frames.PostalInfoInternational,
		Address: frames.Address{
			City:          "Bandung",
			CountryCode:   "ID",
			StateProvince: "Jawa Barat",
			PostalCode:    "40111",
			Street:        []string{"Jln. Baru No. 10"},
		},
	})

	// add / rem: status flag transitions
	frame.AddStatus(frames.ContactStatus{ContactStatusType: frames.ContactStatusOk})
	frame.RemoveStatus(frames.ContactStatus{ContactStatusType: frames.ContactStatusClientDeleteProhibited})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.UpdateContact(ctx, frame)
	if err != nil {
		fmt.Printf("UpdateContact transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("UpdateContact error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)
	fmt.Println("Contact updated successfully.")
}
