package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// InfoContact retrieves the full record of a contact object.
//
// RFC 5733 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.2
//
// Authorisation
//
// Sensitive fields (postalInfo, voice, fax, email, authInfo) are returned
// only to the sponsoring registrar. Non-sponsoring registrars may include
// the contact's authInfo password to receive the full record:
//
//   frame.SetAuthInfo("contact-password")
//
// PII redaction
//
// The <contact:disclose> element on the response indicates which fields
// the registry will publish in WHOIS / RDAP. flag="0" means the listed
// fields MUST NOT be disclosed publicly; flag="1" means they MAY.
func InfoContact(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.ContactInfoType{}
	frame.SetContact("example-123456")
	// Uncomment to include authInfo when querying a contact you do not sponsor:
	//   frame.SetAuthInfo("pandi123")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.InfoContact(ctx, frame)
	if err != nil {
		fmt.Printf("InfoContact transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.ContactInfoDataType{}, nil)
	if err != nil {
		fmt.Printf("InfoContact error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	d := resp.ResultData.(*frames.ContactInfoDataType).InfoData

	fmt.Println("Contact Object:")
	fmt.Printf("  ID            : %s\n", d.Name)
	fmt.Printf("  ROID          : %s\n", d.ROID)
	fmt.Printf("  Email         : %s\n", d.Email)
	if d.Voice != nil {
		fmt.Printf("  Voice         : %s", d.Voice.Value)
		if d.Voice.X != "" {
			fmt.Printf(" ext.%s", d.Voice.X)
		}
		fmt.Println()
	}
	if d.Fax != nil {
		fmt.Printf("  Fax           : %s\n", d.Fax.Value)
	}
	fmt.Printf("  Sponsor       : %s\n", d.ClientID)
	fmt.Printf("  Create ID     : %s\n", d.CreateID)
	fmt.Printf("  Created       : %s\n", formatTime(d.CreateDate))
	if t := formatTimePtr(d.UpdateDate); t != "" {
		fmt.Printf("  Last Updated  : %s (by %s)\n", t, d.UpdateID)
	}
	if t := formatTimePtr(d.TransferDate); t != "" {
		fmt.Printf("  Transferred   : %s\n", t)
	}
	if d.AuthInfo != nil && d.AuthInfo.Password != "" {
		fmt.Printf("  AuthInfo      : %s\n", d.AuthInfo.Password)
	}

	if len(d.Status) > 0 {
		fmt.Println("Status flags:")
		for _, s := range d.Status {
			fmt.Printf("  • %s\n", s.ContactStatusType)
		}
	}

	for _, p := range d.PostalInfo {
		fmt.Printf("Postal info [%s]:\n", p.Type)
		fmt.Printf("  Name         : %s\n", p.Name)
		if p.Organization != "" {
			fmt.Printf("  Organization : %s\n", p.Organization)
		}
		for i, street := range p.Address.Street {
			fmt.Printf("  Street[%d]    : %s\n", i+1, street)
		}
		fmt.Printf("  City         : %s\n", p.Address.City)
		if p.Address.StateProvince != "" {
			fmt.Printf("  Province     : %s\n", p.Address.StateProvince)
		}
		if p.Address.PostalCode != "" {
			fmt.Printf("  Postal Code  : %s\n", p.Address.PostalCode)
		}
		fmt.Printf("  Country      : %s\n", p.Address.CountryCode)
	}

	if d.Disclose != nil {
		direction := "DISCLOSE"
		if !d.Disclose.Flag {
			direction = "HIDE"
		}
		fmt.Printf("Disclose policy (flag=%v → %s):\n", d.Disclose.Flag, direction)
		if d.Disclose.Voice != nil {
			fmt.Println("  • voice")
		}
		if d.Disclose.Fax != nil {
			fmt.Println("  • fax")
		}
		if d.Disclose.Email != nil {
			fmt.Println("  • email")
		}
		if d.Disclose.Name != nil {
			fmt.Printf("  • name (type=%s)\n", d.Disclose.Name.Type)
		}
		if d.Disclose.Organization != nil {
			fmt.Printf("  • org (type=%s)\n", d.Disclose.Organization.Type)
		}
		if d.Disclose.Address != nil {
			fmt.Printf("  • addr (type=%s)\n", d.Disclose.Address.Type)
		}
	}
}
