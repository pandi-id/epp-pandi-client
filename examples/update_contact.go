package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// UpdateContact changes email, voice and postal info and rotates authInfo.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
func UpdateContact(client *epp.Client) error {
	cmd := &frames.ContactUpdateType{}
	cmd.SetContactID("contact-001")
	cmd.ChangeEmail("budi.new@example.id")
	cmd.ChangeVoice(frames.E164Type{Value: "+62.2187654321"})
	cmd.ChangePostalInfo(frames.PostalInfo{
		Type: frames.PostalInfoInternational,
		Name: "Budi Santoso",
		Address: frames.Address{
			Street:      []string{"Jl. Baru No. 2"},
			City:        "Bandung",
			CountryCode: "ID",
		},
	})
	cmd.ChangeAuthInfo("n3wC0ntactP@ss")

	raw, err := client.UpdateContact(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("update contact: %w", err)
	}
	resp, err := epp.DecodeResponse(raw)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	return nil
}
