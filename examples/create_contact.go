package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CreateContact registers a new contact object.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
func CreateContact(client *epp.Client) {
	frame := &frames.ContactCreateType{}
	frame.SetContactId("example-123456")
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
	frame.SetAuthInfo("pandi123")
	frame.SetEmail("alfa@example.com")

	raw, err := client.CreateContact(context.Background(), frame)
	if err != nil {
		fmt.Printf("CreateContact error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.ContactCreateDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	data := resp.ResultData.(*frames.ContactCreateDataType).CreateData
	fmt.Printf("Contact ID     : %s\n", data.Name)
	fmt.Printf("Created Date   : %s\n", data.CreateDate.Format("2006-01-02T15:04:05Z"))
}
