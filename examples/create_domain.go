package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CreateDomain registers a new domain.
//
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// Required fields  : name, registrant, authInfo
// Recommended      : admin + tech contacts, period, nameservers
// PANDI extension  : "billing" contact type (beyond the RFC-standard admin/tech)
//
// Common errors
//
//	2003 Required parameter missing — typically a missing contact or authInfo
//	2302 Object exists              — name already registered
//	2306 Parameter value policy     — name violates registry naming policy
func CreateDomain(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainCreateType{}
	frame.SetDomain("newdomain.id")
	frame.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	frame.SetRegistrant("contact-reg-001")
	frame.AddContact(frames.Contact{Name: "contact-adm-001", Type: "admin"})
	frame.AddContact(frames.Contact{Name: "contact-tec-001", Type: "tech"})
	frame.AddContact(frames.Contact{Name: "contact-bil-001", Type: "billing"})
	frame.SetAuthInfo("s3cur3P@ss")
	frame.AddAddr("ns1.example.id")
	frame.AddAddr("ns2.example.id")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CreateDomain(ctx, frame)
	if err != nil {
		fmt.Printf("CreateDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.DomainCreateDataType{}, nil)
	if err != nil {
		fmt.Printf("CreateDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Println("Domain Created:")
	fmt.Printf("  Name    : %s\n", data.Name)
	fmt.Printf("  Created : %s\n", formatTime(data.CreateDate))
	fmt.Printf("  Expires : %s\n", formatTime(data.ExpireDate))
}

// CreateDomainWithDNSSEC registers a domain that delegates DNSSEC DS records.
//
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
// RFC 5910 Section 5.2:   https://www.rfc-editor.org/rfc/rfc5910.html#section-5.2
//
// DS records (Delegation Signer, RFC 4034 §5) link the parent zone to the
// child zone's signing keys. Each <secDNS:dsData> entry holds:
//
//   keyTag      uint16 — identifies the DNSKEY RR
//   alg         uint   — DNSSEC signing algorithm (5/7/8/13/14, RFC 8624)
//   digestType  uint   — DS digest algorithm (1=SHA-1, 2=SHA-256, 4=SHA-384)
//   digest      hex    — digest of the DNSKEY RR
//
// The frames.NewDNSSECDataSet constructor enforces RFC 5910 §2.2's mutual
// exclusivity between dsData and keyData inside a single create extension.
func CreateDomainWithDNSSEC(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainCreateType{}
	frame.SetDomain("secureddomain.id")
	frame.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	frame.SetRegistrant("contact-reg-001")
	frame.AddContact(frames.Contact{Name: "contact-adm-001", Type: "admin"})
	frame.AddContact(frames.Contact{Name: "contact-tec-001", Type: "tech"})
	frame.AddContact(frames.Contact{Name: "contact-bil-001", Type: "billing"})
	frame.SetAuthInfo("s3cur3P@ss")
	frame.AddAddr("ns1.example.id")
	frame.AddAddr("ns2.example.id")

	dsData := frames.NewDNSSECDataSet(
		frames.DNSSEC{
			KeyTag:     45114,
			Algorithm:  13, // ECDSAP256SHA256 (RFC 6605)
			DigestType: 2,  // SHA-256
			Digest:     "4978CA3D92CD618CC8079A6262C0F3C6C27F60F5CDF4DD366F18ABE1D10C010C",
		},
	)
	frame.AddDnssec(frames.DNSSECExtensionCreateType{Create: dsData})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CreateDomain(ctx, frame)
	if err != nil {
		fmt.Printf("CreateDomainWithDNSSEC transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.DomainCreateDataType{}, nil)
	if err != nil {
		fmt.Printf("CreateDomainWithDNSSEC error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Println("DNSSEC-signed Domain Created:")
	fmt.Printf("  Name    : %s\n", data.Name)
	fmt.Printf("  Created : %s\n", formatTime(data.CreateDate))
	fmt.Printf("  Expires : %s\n", formatTime(data.ExpireDate))
}

// CreateDomainLaunchSunrise registers a domain during the TMCH sunrise phase.
//
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// Sunrise registrations require a Signed Mark Data (SMD) file issued by the
// ICANN Trademark Clearinghouse. The base64-encoded SMD goes inside the
// <launch:smd> element (LaunchCreateSunrise.SignedMark). Obtain the SMD via
// https://smd.trademark-clearinghouse.com.
//
// On success the server may return result code 1001 ("action pending") if
// the SMD requires asynchronous validation; the client should later poll
// (RFC 5730 §2.9.2.3) for the application result.
func CreateDomainLaunchSunrise(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainCreateType{}
	frame.SetDomain("my-trademark.id")
	frame.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	frame.SetRegistrant("contact-reg-001")
	frame.AddContact(frames.Contact{Name: "contact-adm-001", Type: "admin"})
	frame.AddContact(frames.Contact{Name: "contact-tec-001", Type: "tech"})
	frame.AddContact(frames.Contact{Name: "contact-bil-001", Type: "billing"})
	frame.SetAuthInfo("s3cur3P@ss")
	frame.AddAddr("ns1.example.id")
	frame.AddAddr("ns2.example.id")

	const smdBase64 = "MIIEuTCCA6GgAwIBAgIBBjANBgkqhkiG9w0BAQsFADBvMQswCQYDVQQ..." // truncated for example
	frame.SetExtension(frames.LaunchExtensionCreateSunriseType{
		Create: frames.LaunchCreateSunrise{
			Phase:      frames.LaunchPhase{Name: "sunrise"},
			SignedMark: smdBase64,
		},
	})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CreateDomain(ctx, frame)
	if err != nil {
		fmt.Printf("CreateDomainLaunchSunrise transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	// LaunchCreateDataType carries the server-assigned applicationID used to
	// poll for the final sunrise-application outcome.
	resp, err := parseResponse(raw,
		&frames.DomainCreateDataType{},
		&frames.LaunchCreateDataType{},
	)
	if err != nil {
		fmt.Printf("CreateDomainLaunchSunrise error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Println("Sunrise Application Submitted:")
	fmt.Printf("  Name    : %s\n", data.Name)
	fmt.Printf("  Created : %s\n", formatTime(data.CreateDate))
	fmt.Printf("  Expires : %s\n", formatTime(data.ExpireDate))

	if ext, ok := resp.Extension.(*frames.LaunchCreateDataType); ok && ext.CreateData.ApplicationID != "" {
		fmt.Printf("  Phase   : %s\n", ext.CreateData.Phase.Name)
		fmt.Printf("  App ID  : %s\n", ext.CreateData.ApplicationID)
		fmt.Println("  ↳ Use this Application ID to poll for the final sunrise outcome.")
	}
}

// CreateDomainLaunchClaims registers a domain during the TMCH claims phase.
//
// RFC 8334 Section 3.3.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3.2
//
// Claims-phase registration requires the registrar to:
//
//   1. Run LaunchCheckDomain on the candidate name to obtain claimKey
//      entries from the TMCH;
//   2. Fetch the Claims Notice from TMCH using the claimKey;
//   3. Display the notice to the registrant and capture explicit acceptance
//      (acceptedDate);
//   4. Send the create command below with the claim noticeID, the notice
//      expiry (notAfter) returned by the TMCH lookup, and the captured
//      acceptedDate inside <launch:notice>.
//
// Server-side validation rejects the create if acceptedDate falls outside
// the notice's validity window or if the noticeID is unknown.
func CreateDomainLaunchClaims(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainCreateType{}
	frame.SetDomain("claimed-name.id")
	frame.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	frame.SetRegistrant("contact-reg-001")
	frame.AddContact(frames.Contact{Name: "contact-adm-001", Type: "admin"})
	frame.AddContact(frames.Contact{Name: "contact-tec-001", Type: "tech"})
	frame.AddContact(frames.Contact{Name: "contact-bil-001", Type: "billing"})
	frame.SetAuthInfo("s3cur3P@ss")

	frame.SetExtension(frames.LaunchExtensionCreateClaimsType{
		Create: frames.LaunchCreateClaims{
			Phase: frames.LaunchPhase{Name: "claims"},
			Notices: []frames.LaunchNotice{
				{
					NoticeID:     "49FD46E6C4B45C55D4AC",
					NotAfter:     "2026-06-01T09:00:00.0Z", // from TMCH claim lookup
					AcceptedDate: "2026-05-13T08:00:00.0Z", // captured at registrant consent
				},
			},
		},
	})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CreateDomain(ctx, frame)
	if err != nil {
		fmt.Printf("CreateDomainLaunchClaims transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.DomainCreateDataType{}, nil)
	if err != nil {
		fmt.Printf("CreateDomainLaunchClaims error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Println("Claims-phase Domain Created:")
	fmt.Printf("  Name    : %s\n", data.Name)
	fmt.Printf("  Created : %s\n", formatTime(data.CreateDate))
	fmt.Printf("  Expires : %s\n", formatTime(data.ExpireDate))
}
