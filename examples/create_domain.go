package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CreateDomain registers a new domain name.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// Required: name, registrant, admin/tech contacts, authInfo.
// Optional: period (defaults to 1y), nameservers.
func CreateDomain(client *epp.Client) {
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

	raw, err := client.CreateDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("CreateDomain error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainCreateDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain Name    : %s\n", data.Name)
	fmt.Printf("Created Date   : %s\n", data.CreateDate.Format("2006-01-02T15:04:05Z"))
	fmt.Printf("Expire Date    : %s\n", data.ExpireDate.Format("2006-01-02T15:04:05Z"))
}

// CreateDomainWithDNSSEC registers a new domain with DNSSEC DS records.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
// RFC 5910 Section 5.2:   https://www.rfc-editor.org/rfc/rfc5910.html#section-5.2
func CreateDomainWithDNSSEC(client *epp.Client) {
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
	frame.AddDnssec(frames.DNSSECExtensionCreateType{Create: dsData})

	raw, err := client.CreateDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("CreateDomainWithDNSSEC error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainCreateDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain Name    : %s\n", data.Name)
	fmt.Printf("Created Date   : %s\n", data.CreateDate.Format("2006-01-02T15:04:05Z"))
	fmt.Printf("Expire Date    : %s\n", data.ExpireDate.Format("2006-01-02T15:04:05Z"))
}

// CreateDomainLaunchSunrise registers a domain during the Sunrise launch phase.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// A base64-encoded Signed Mark Data (SMD) file from the TMCH is required.
func CreateDomainLaunchSunrise(client *epp.Client) {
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

	// Obtain the SMD file from https://smd.trademark-clearinghouse.com
	const smdBase64 = "MIIEuTCCA6GgAwIBAgIBBjANBgkqhkiG9w0BAQsFADBvMQswCQYDVQQ..." // truncated
	frame.SetExtension(frames.LaunchExtensionCreateSunriseType{
		Create: frames.LaunchCreateSunrise{
			Phase:      frames.LaunchPhase{Name: "sunrise"},
			SignedMark: smdBase64,
		},
	})

	raw, err := client.CreateDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("CreateDomainLaunchSunrise error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainCreateDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain Name    : %s\n", data.Name)
	fmt.Printf("Created Date   : %s\n", data.CreateDate.Format("2006-01-02T15:04:05Z"))
	fmt.Printf("Expire Date    : %s\n", data.ExpireDate.Format("2006-01-02T15:04:05Z"))
}

// CreateDomainLaunchClaims registers a domain during the Claims launch phase.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// The noticeID and timestamp are obtained from the TMCH claims check response.
// The registrar must present the claims notice to the registrant and record acceptance.
func CreateDomainLaunchClaims(client *epp.Client) {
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
					NotAfter:     "2026-06-01T09:00:00.0Z",
					AcceptedDate: "2026-05-13T08:00:00.0Z",
				},
			},
		},
	})

	raw, err := client.CreateDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("CreateDomainLaunchClaims error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainCreateDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain Name    : %s\n", data.Name)
	fmt.Printf("Created Date   : %s\n", data.CreateDate.Format("2006-01-02T15:04:05Z"))
	fmt.Printf("Expire Date    : %s\n", data.ExpireDate.Format("2006-01-02T15:04:05Z"))
}
