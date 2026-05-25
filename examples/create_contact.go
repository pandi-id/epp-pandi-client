package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CreateContact registers a new contact object.
//
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
//
// Required: id, at least one postalInfo, email, authInfo.
// Optional: voice, fax, additional postalInfo (one each of "int" and "loc"),
//           disclose.
//
// postalInfo
//
// PANDI accepts both an internationalised (ASCII) entry and a local-script
// (Latin or Unicode) entry. Including both is recommended for non-ASCII
// registrants because WHOIS and RDAP consumers may request a specific form.
//
//   type="int"  ASCII-only — required for most TLDs
//   type="loc"  Local script — additional / alternate entry
//
// Phone numbers use the E.164 dotted format ("+CC.NUMBER") with an optional
// extension via the x attribute. See RFC 5733 §2.5.
func CreateContact(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.ContactCreateType{}
	frame.SetContactID("example-123456")
	frame.AddVoice(frames.E164Type{Value: "+62.87804650415"})
	frame.AddFax(frames.E164Type{Value: "+62.87804650415"})
	frame.AddPostalInfo(frames.PostalInfo{
		Name:         "Alfa Code",
		Organization: "PANDI",
		Type:         frames.PostalInfoInternational,
		Address: frames.Address{
			City:          "Jakarta",
			CountryCode:   "ID",
			StateProvince: "DKI Jakarta",
			PostalCode:    "12345",
			Street:        []string{"Jln. Satu Langkah", "RT 01 RW 02"},
		},
	})
	frame.SetEmail("alfa@example.com")
	frame.SetAuthInfo("pandi123")

	// Optional: opt the voice/email out of public WHOIS disclosure.
	frame.AddDisclose(frames.Disclose{
		Flag:  false, // false → fields listed MUST NOT be disclosed
		Voice: frames.Empty(),
		Email: frames.Empty(),
	})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CreateContact(ctx, frame)
	if err != nil {
		fmt.Printf("CreateContact transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.ContactCreateDataType{}, nil)
	if err != nil {
		fmt.Printf("CreateContact error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	data := resp.ResultData.(*frames.ContactCreateDataType).CreateData
	fmt.Println("Contact Created:")
	fmt.Printf("  ID      : %s\n", data.Name)
	fmt.Printf("  Created : %s\n", formatTime(data.CreateDate))
}
