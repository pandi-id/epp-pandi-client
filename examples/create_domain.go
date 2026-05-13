package examples

import (
	"context"
	"encoding/xml"
	"fmt"
	"log"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CreateDomain registers a new domain name.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// Required: name, registrant, admin/tech contacts, authInfo.
// Optional: period (defaults to 1y), nameservers.
func CreateDomain(client *epp.Client) {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("newdomain.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: "admin"})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: "tech"})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: "billing"})
	cmd.SetAuthInfo("s3cur3P@ss")

	// Add nameservers by host object reference
	cmd.AddAddr("ns1.example.id")
	cmd.AddAddr("ns2.example.id")

	raw, err := client.CreateDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("create domain: %v", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCreateDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain:  %s\n", data.Name)
	fmt.Printf("Created: %s\n", data.CreateDate.Format("2006-01-02"))
	fmt.Printf("Expires: %s\n", data.ExpireDate.Format("2006-01-02"))
}

// CreateDomainWithDNSSEC registers a new domain with DNSSEC DS records.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
// RFC 5910 Section 5.2:   https://www.rfc-editor.org/rfc/rfc5910.html#section-5.2
func CreateDomainWithDNSSEC(client *epp.Client) {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("secureddomain.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: "admin"})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: "tech"})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: "billing"})
	cmd.SetAuthInfo("s3cur3P@ss")
	cmd.AddAddr("ns1.example.id")
	cmd.AddAddr("ns2.example.id")

	// DS records — use NewDNSSECDataSet to ensure mutual exclusivity with keyData.
	// RFC 5910 Section 2.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-2.2
	dsData := frames.NewDNSSECDataSet(
		frames.DNSSEC{
			KeyTag:     45114,
			Algorithm:  13, // ECDSA Curve P-256 with SHA-256
			DigestType: 2,  // SHA-256
			Digest:     "4978CA3D92CD618CC8079A6262C0F3C6C27F60F5CDF4DD366F18ABE1D10C010C",
		},
	)
	cmd.AddDnssec(frames.DNSSECExtensionCreateType{Create: dsData})

	raw, err := client.CreateDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("create domain with dnssec: %v", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCreateDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain:  %s\n", data.Name)
	fmt.Printf("Created: %s\n", data.CreateDate.Format("2006-01-02"))
	fmt.Printf("Expires: %s\n", data.ExpireDate.Format("2006-01-02"))
}

// CreateDomainLaunchSunrise registers a domain during the Sunrise launch phase.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// A base64-encoded Signed Mark Data (SMD) file from the TMCH is required.
func CreateDomainLaunchSunrise(client *epp.Client) {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("my-trademark.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: "admin"})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: "tech"})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: "billing"})
	cmd.SetAuthInfo("s3cur3P@ss")
	cmd.AddAddr("ns1.example.id")
	cmd.AddAddr("ns2.example.id")

	// Obtain the SMD file from https://smd.trademark-clearinghouse.com
	const smdBase64 = "MIIEuTCCA6GgAwIBAgIBBjANBgkqhkiG9w0BAQsFADBvMQswCQYDVQQ..." // truncated
	cmd.SetExtension(frames.LaunchExtensionCreateSunriseType{
		Create: frames.LaunchCreateSunrise{
			Phase:      frames.LaunchPhase{Name: "sunrise"},
			SignedMark: smdBase64,
		},
	})

	raw, err := client.CreateDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("create domain sunrise: %v", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCreateDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain:  %s\n", data.Name)
	fmt.Printf("Created: %s\n", data.CreateDate.Format("2006-01-02"))
	fmt.Printf("Expires: %s\n", data.ExpireDate.Format("2006-01-02"))
}

// CreateDomainLaunchClaims registers a domain during the Claims launch phase.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// The noticeID and timestamp are obtained from the TMCH claims check response.
// The registrar must present the claims notice to the registrant and record acceptance.
func CreateDomainLaunchClaims(client *epp.Client) {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("claimed-name.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: "admin"})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: "tech"})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: "billing"})
	cmd.SetAuthInfo("s3cur3P@ss")

	cmd.SetExtension(frames.LaunchExtensionCreateClaimsType{
		Create: frames.LaunchCreateClaims{
			Phase: frames.LaunchPhase{Name: "claims"},
			Notices: []frames.LaunchNotice{
				{
					NoticeID:     "49FD46E6C4B45C55D4AC",
					NotAfter:     "2026-06-01T09:00:00.0Z",
					AcceptedDate: "2026-05-13T08:00:00.0Z",
				},
			},
		},
	})

	raw, err := client.CreateDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("create domain claims: %v", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCreateDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain:  %s\n", data.Name)
	fmt.Printf("Created: %s\n", data.CreateDate.Format("2006-01-02"))
	fmt.Printf("Expires: %s\n", data.ExpireDate.Format("2006-01-02"))
}
