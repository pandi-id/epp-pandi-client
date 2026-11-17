package examples

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CreateDomain registers a new domain name.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// Required: name, registrant, admin/tech contacts, authInfo.
// Optional: period (defaults to 1y), nameservers.
func CreateDomain(client *epp.Client) error {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("newdomain.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: frames.ContactTypeAdmin})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: frames.ContactTypeTech})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: frames.ContactTypeBilling})
	cmd.SetAuthInfo("s3cur3P@ss")

	// Add nameservers by host object reference
	cmd.AddHostObj("ns1.example.id")
	cmd.AddHostObj("ns2.example.id")

	raw, err := client.CreateDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("create domain: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCreateDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain:  %s\n", data.Name)
	fmt.Printf("Created: %s\n", data.CreateDate.Format("2006-01-02"))
	fmt.Printf("Expires: %s\n", data.ExpireDate.Format("2006-01-02"))
	return nil
}

// CreateDomainWithDNSSEC registers a new domain with DNSSEC DS records.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
// RFC 5910 Section 5.2:   https://www.rfc-editor.org/rfc/rfc5910.html#section-5.2
func CreateDomainWithDNSSEC(client *epp.Client) error {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("secureddomain.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: frames.ContactTypeAdmin})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: frames.ContactTypeTech})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: frames.ContactTypeBilling})
	cmd.SetAuthInfo("s3cur3P@ss")
	cmd.AddHostObj("ns1.example.id")
	cmd.AddHostObj("ns2.example.id")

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
		return fmt.Errorf("create domain with dnssec: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCreateDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain:  %s\n", data.Name)
	fmt.Printf("Created: %s\n", data.CreateDate.Format("2006-01-02"))
	fmt.Printf("Expires: %s\n", data.ExpireDate.Format("2006-01-02"))
	return nil
}

// CreateDomainLaunchSunrise registers a domain during the Sunrise launch phase.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// A base64-encoded Signed Mark Data (SMD) file from the TMCH is required.
func CreateDomainLaunchSunrise(client *epp.Client) error {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("my-trademark.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: frames.ContactTypeAdmin})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: frames.ContactTypeTech})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: frames.ContactTypeBilling})
	cmd.SetAuthInfo("s3cur3P@ss")
	cmd.AddHostObj("ns1.example.id")
	cmd.AddHostObj("ns2.example.id")

	// The SMD file is downloaded from the TMCH (https://www.trademark-clearinghouse.com).
	// ParseSMD accepts the .smd file as-is and yields the base64 payload plus the
	// decoded mark, so the label and validity window can be checked locally first.
	smdFile := os.Getenv("EPP_SMD_FILE")
	if smdFile == "" {
		return fmt.Errorf("set EPP_SMD_FILE to the path of a TMCH .smd file")
	}
	raw, err := os.ReadFile(smdFile)
	if err != nil {
		return fmt.Errorf("read smd: %w", err)
	}
	smd, err := frames.ParseSMD(raw)
	if err != nil {
		return err
	}
	if err := smd.SignedMark.ValidAt(time.Now()); err != nil {
		return err
	}
	if !smd.SignedMark.Covers("my-trademark") {
		return fmt.Errorf("smd %s does not cover label my-trademark (labels: %v)", smd.SignedMark.ID, smd.SignedMark.Mark.Labels())
	}
	cmd.SetExtension(frames.NewSunriseCreate(smd.Encoded))

	raw, err = client.CreateDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("create domain sunrise: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCreateDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain:  %s\n", data.Name)
	fmt.Printf("Created: %s\n", data.CreateDate.Format("2006-01-02"))
	fmt.Printf("Expires: %s\n", data.ExpireDate.Format("2006-01-02"))
	return nil
}

// CreateDomainLaunchClaims registers a domain during the Claims launch phase.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// The noticeID and timestamp are obtained from the TMCH claims check response.
// The registrar must present the claims notice to the registrant and record acceptance.
func CreateDomainLaunchClaims(client *epp.Client) error {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("claimed-name.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: frames.ContactTypeAdmin})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: frames.ContactTypeTech})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: frames.ContactTypeBilling})
	cmd.SetAuthInfo("s3cur3P@ss")

	cmd.SetExtension(frames.LaunchExtensionCreateClaimsType{
		Create: frames.LaunchCreateClaims{
			Phase: frames.LaunchPhase{Name: "claims"},
			Notices: []frames.LaunchNotice{
				frames.NewLaunchNotice("49FD46E6C4B45C55D4AC", "2026-06-01T09:00:00.0Z", "2026-05-13T08:00:00.0Z"),
			},
		},
	})

	raw, err := client.CreateDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("create domain claims: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCreateDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	data := resp.ResultData.(*frames.DomainCreateDataType).CreateData
	fmt.Printf("Domain:  %s\n", data.Name)
	fmt.Printf("Created: %s\n", data.CreateDate.Format("2006-01-02"))
	fmt.Printf("Expires: %s\n", data.ExpireDate.Format("2006-01-02"))
	return nil
}
