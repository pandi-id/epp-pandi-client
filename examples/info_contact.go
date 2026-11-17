package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// InfoContact retrieves a contact object.
// RFC 5733 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.2
//
// authInfo is optional; without it the server only returns authInfo to the
// sponsoring client.
func InfoContact(client *epp.Client) error {
	cmd := &frames.ContactInfoType{}
	cmd.SetContact("contact-001")

	raw, err := client.InfoContact(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("info contact: %w", err)
	}

	resp, data, err := epp.Decode[frames.ContactInfoDataType](raw, nil)
	if err != nil {
		return err
	}
	d := data.InfoData
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("ID:      %s\nROID:    %s\nEmail:   %s\nSponsor: %s\n", d.Name, d.ROID, d.Email, d.ClientID)
	if d.Voice != nil {
		fmt.Printf("Voice:   %s\n", d.Voice.Value)
	}
	for _, p := range d.PostalInfo {
		fmt.Printf("Postal[%s]: %s / %s, %s %s\n", p.Type, p.Name, p.Address.City, p.Address.PostalCode, p.Address.CountryCode)
	}
	for _, s := range d.Status {
		fmt.Printf("Status:  %s\n", s.ContactStatusType)
	}
	if d.AuthInfo != nil {
		fmt.Printf("AuthInfo: %s\n", d.AuthInfo.Password)
	}
	return nil
}
