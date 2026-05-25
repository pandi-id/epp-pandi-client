package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// UpdateDomain demonstrates domain update: add/remove nameservers, contacts,
// statuses, and change registrant or authInfo.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
func UpdateDomain(client *epp.Client) {
	frame := &frames.DomainUpdateType{}
	frame.SetDomain("example.id")

	// Add nameservers and a new admin contact, and set clientHold status.
	frame.AddData(frames.DomainAddRemove{
		NameServer: frames.NameServer{
			HostObject: []string{"ns3.example.id", "ns4.example.id"},
		},
		Contact: []frames.Contact{
			{Name: "contact-adm-002", Type: "admin"},
		},
		Status: []frames.DomainStatus{
			{DomainStatusType: frames.DomainStatusClientHold},
		},
	})

	// Remove old nameservers and the previous admin contact.
	frame.RemoveData(frames.DomainAddRemove{
		NameServer: frames.NameServer{
			HostObject: []string{"ns1.example.id", "ns2.example.id"},
		},
		Contact: []frames.Contact{
			{Name: "contact-adm-001", Type: "admin"},
		},
	})

	// Change registrant and rotate authInfo.
	frame.ChangeData(frames.DomainChange{
		Registrant: "contact-reg-002",
		AuthInfo:   &frames.AuthInfo{Password: "n3wP@ss!"},
	})

	raw, err := client.UpdateDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("UpdateDomain error: %v\n", err)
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

// UpdateDomainDNSSEC updates the DNSSEC delegation signer records for a domain.
// RFC 5910 Section 5.3: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.3
func UpdateDomainDNSSEC(client *epp.Client) {
	frame := &frames.DomainUpdateType{}
	frame.SetDomain("secureddomain.id")

	frame.ChangeDnssec(frames.DNSSECExtensionUpdateType{
		Update: frames.DNSSECExtensionUpdate{
			// Remove all existing DS records before adding new ones.
			Remove: frames.DNSSECRemove{
				All: &frames.DNSSECRemoveAll{Value: true},
			},
			// Add updated DS records.
			Add: frames.NewDNSSECDataSet(
				frames.DNSSEC{
					KeyTag:     12345,
					Algorithm:  13,
					DigestType: 2,
					Digest:     "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2",
				},
			),
		},
	})

	raw, err := client.UpdateDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("UpdateDomainDNSSEC error: %v\n", err)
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
