package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// UpdateDomain modifies an existing domain: add/remove nameservers, contacts,
// and statuses, and change the registrant or authInfo.
//
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
//
// Three sub-blocks may be present (at least one is required):
//
//   <add>  — add NS, contacts, or client status flags
//   <rem>  — remove NS, contacts, or client status flags
//   <chg>  — replace registrant and/or authInfo
//
// Operations are applied atomically: either the whole update succeeds or
// none of it does. Status flags prefixed "server" cannot be set by the
// registrar; the server controls those.
//
// Common errors
//
//	2304 Object status prohibits operation — e.g. clientUpdateProhibited set
//	2305 Object association prohibits      — removing a linked contact
func UpdateDomain(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainUpdateType{}
	frame.SetDomain("example.id")

	// Add: new NS hosts, a new admin contact, and apply clientHold.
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

	// Remove: previous NS hosts and the old admin contact.
	frame.RemoveData(frames.DomainAddRemove{
		NameServer: frames.NameServer{
			HostObject: []string{"ns1.example.id", "ns2.example.id"},
		},
		Contact: []frames.Contact{
			{Name: "contact-adm-001", Type: "admin"},
		},
	})

	// Change: registrant + authInfo rotation.
	frame.ChangeData(frames.DomainChange{
		Registrant: "contact-reg-002",
		AuthInfo:   &frames.AuthInfo{Password: "n3wP@ss!"},
	})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.UpdateDomain(ctx, frame)
	if err != nil {
		fmt.Printf("UpdateDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	// Update commands return no result data — only the standard <result>.
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("UpdateDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)
	fmt.Println("Domain updated successfully.")
}

// UpdateDomainDNSSEC replaces the DNSSEC DS records for a domain.
//
// RFC 5910 Section 4.1.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-4.1.2
//
// The DNSSEC update extension uses three sub-blocks:
//
//   <secDNS:add> — add new DS or keyData records
//   <secDNS:rem> — remove specific records or all via <secDNS:all>true
//   <secDNS:chg> — update only the maxSigLife value
//
// This example performs a full rollover: remove all existing DS records and
// add a new one. The urgent attribute requests propagation faster than the
// standard 24 h server delay (registries may ignore it).
func UpdateDomainDNSSEC(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainUpdateType{}
	frame.SetDomain("secureddomain.id")

	frame.ChangeDnssec(frames.DNSSECExtensionUpdateType{
		Update: frames.DNSSECExtensionUpdate{
			// Strip every existing DS record before installing the new key.
			Remove: frames.DNSSECRemove{
				All: &frames.DNSSECRemoveAll{Value: true},
			},
			// Install the replacement DS record.
			Add: frames.NewDNSSECDataSet(
				frames.DNSSEC{
					KeyTag:     12345,
					Algorithm:  13, // ECDSAP256SHA256
					DigestType: 2,  // SHA-256
					Digest:     "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2",
				},
			),
		},
	})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.UpdateDomain(ctx, frame)
	if err != nil {
		fmt.Printf("UpdateDomainDNSSEC transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("UpdateDomainDNSSEC error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)
	fmt.Println("DS records updated successfully.")
}
