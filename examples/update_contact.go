package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// UpdateContact modifies the attributes of an existing contact object.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
func UpdateContact(client *epp.Client) {
	frame := &frames.ContactUpdateType{}
	frame.SetContactId("example-123456")

	// Change mutable fields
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

	// Add / remove status flags (optional)
	frame.AddStatus(frames.ContactStatus{
		Status:            "ok",
		ContactStatusType: frames.ContactStatusOk,
	})
	frame.RemoveStatus(frames.ContactStatus{
		Status:            "clientDeleteProhibited",
		ContactStatusType: frames.ContactStatusClientDeleteProhibited,
	})

	raw, err := client.UpdateContact(context.Background(), frame)
	if err != nil {
		fmt.Printf("UpdateContact error: %v\n", err)
		return
	}

	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)
}
