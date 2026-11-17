package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// UpdateDomain demonstrates domain update: add/remove nameservers, contacts,
// statuses, and change registrant or authInfo.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
func UpdateDomain(client *epp.Client) error {
	cmd := &frames.DomainUpdateType{}
	cmd.SetDomain("example.id")

	// Add nameservers and a new admin contact, and set clientHold status.
	cmd.AddData(frames.DomainAddRemove{
		NameServer: &frames.NameServer{
			HostObject: []string{"ns3.example.id", "ns4.example.id"},
		},
		Contact: []frames.Contact{
			{Name: "contact-adm-002", Type: frames.ContactTypeAdmin},
		},
		Status: []frames.DomainStatus{
			{DomainStatusType: frames.DomainStatusClientHold},
		},
	})

	// Remove old nameservers and the previous admin contact.
	cmd.RemoveData(frames.DomainAddRemove{
		NameServer: &frames.NameServer{
			HostObject: []string{"ns1.example.id", "ns2.example.id"},
		},
		Contact: []frames.Contact{
			{Name: "contact-adm-001", Type: frames.ContactTypeAdmin},
		},
	})

	// Change registrant and rotate authInfo.
	cmd.ChangeData(frames.DomainChange{
		Registrant: "contact-reg-002",
		AuthInfo:   &frames.AuthInfo{Password: "n3wP@ss!"},
	})

	raw, err := client.UpdateDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("update domain: %w", err)
	}

	var resp frames.Response
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	return nil
}

// UpdateDomainDNSSEC updates the DNSSEC delegation signer records for a domain.
// RFC 5910 Section 5.3: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.3
func UpdateDomainDNSSEC(client *epp.Client) error {
	cmd := &frames.DomainUpdateType{}
	cmd.SetDomain("secureddomain.id")

	// Remove all existing DS records, then add the new one.
	// Only the blocks you set are emitted; empty <rem/>/<add/>/<chg/> are never sent.
	var ext frames.DNSSECExtensionUpdateType
	ext.RemoveAll().AddDS(frames.DNSSEC{
		KeyTag:     12345,
		Algorithm:  13,
		DigestType: 2,
		Digest:     "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2",
	})
	cmd.ChangeDnssec(ext)

	raw, err := client.UpdateDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("update domain dnssec: %w", err)
	}

	var resp frames.Response
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	return nil
}
