package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CreateContact creates a contact object with international postal info.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
//
// Required: id, at least one postalInfo (name, city, cc), email, authInfo.
// Optional: org, street, sp, pc, voice, fax, disclose.
func CreateContact(client *epp.Client) error {
	cmd := &frames.ContactCreateType{}
	cmd.SetContactID("contact-001")
	cmd.AddPostalInfo(frames.PostalInfo{
		Type:         frames.PostalInfoInternational,
		Name:         "Budi Santoso",
		Organization: "PT Contoh",
		Address: frames.Address{
			Street:        []string{"Jl. Contoh No. 1", "RT 01 RW 02"},
			City:          "Jakarta",
			StateProvince: "DKI Jakarta",
			PostalCode:    "12345",
			CountryCode:   "ID",
		},
	})
	cmd.AddVoice(frames.E164Type{Value: "+62.2112345678"})
	cmd.SetEmail("budi@example.id")
	cmd.SetAuthInfo("c0ntactP@ss")

	raw, err := client.CreateContact(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("create contact: %w", err)
	}

	resp, data, err := epp.Decode[frames.ContactCreateDataType](raw, nil)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("Contact: %s created %s\n", data.CreateData.Name, data.CreateData.CreateDate.Format("2006-01-02"))
	return nil
}
