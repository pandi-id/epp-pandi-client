package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// InfoContact retrieves detailed information about a contact object.
// RFC 5733 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.2
func InfoContact(client *epp.Client) {
	frame := &frames.ContactInfoType{}
	frame.SetContact("example-123456")
	// frame.SetAuthInfo("pandi123") // optional: include authInfo to retrieve sensitive fields

	raw, err := client.InfoContact(context.Background(), frame)
	if err != nil {
		fmt.Printf("InfoContact error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.ContactInfoDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	d := resp.ResultData.(*frames.ContactInfoDataType).InfoData
	fmt.Printf("Contact ID     : %s\n", d.Name)
	fmt.Printf("ROID           : %s\n", d.ROID)
	fmt.Printf("Email          : %s\n", d.Email)
	if d.Voice != nil {
		fmt.Printf("Voice          : %s\n", d.Voice.Value)
	}
	if d.Fax != nil {
		fmt.Printf("Fax            : %s\n", d.Fax.Value)
	}
	fmt.Printf("Client ID      : %s\n", d.ClientID)
	fmt.Printf("Create ID      : %s\n", d.CreateID)
	fmt.Printf("Created Date   : %s\n", d.CreateDate.Format("2006-01-02T15:04:05Z"))
	if d.UpdateDate != nil {
		fmt.Printf("Updated Date   : %s\n", d.UpdateDate.Format("2006-01-02T15:04:05Z"))
	}

	fmt.Println("Status:")
	for _, s := range d.Status {
		fmt.Printf("  %s\n", s.ContactStatusType)
	}

	fmt.Println("Postal Info:")
	for _, p := range d.PostalInfo {
		fmt.Printf("  Type         : %s\n", p.Type)
		fmt.Printf("  Name         : %s\n", p.Name)
		fmt.Printf("  Organization : %s\n", p.Organization)
		fmt.Printf("  City         : %s\n", p.Address.City)
		fmt.Printf("  Province     : %s\n", p.Address.StateProvince)
		fmt.Printf("  Postal Code  : %s\n", p.Address.PostalCode)
		fmt.Printf("  Country      : %s\n", p.Address.CountryCode)
		for i, street := range p.Address.Street {
			fmt.Printf("  Street[%d]    : %s\n", i+1, street)
		}
	}

	if d.AuthInfo != nil && d.AuthInfo.Password != "" {
		fmt.Printf("Auth Info      : %s\n", d.AuthInfo.Password)
	}
}
