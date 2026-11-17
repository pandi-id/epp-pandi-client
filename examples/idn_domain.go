package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CreateDomainIDN registers an internationalized domain name, declaring the
// IDN table so the registry can validate the label against the right script.
//
// Two extension dialects exist; pick the one the registry's greeting advertises:
//   - idn-1.0 (draft-ietf-eppext-idnmap): frames.NewIDNCreate(table, uname)
//   - idnLang-1.0 (Verisign):             frames.NewIDNLang(tag)
//
// The domain name itself is always sent as the A-label (punycode).
func CreateDomainIDN(client *epp.Client) error {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("xn--mnchen-3ya.example") // münchen.example
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: frames.ContactTypeAdmin})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: frames.ContactTypeTech})
	cmd.SetAuthInfo("s3cur3P@ss")

	g := client.Greeting()
	switch {
	case g != nil && g.ServiceMenu.SupportsExtension(frames.NameSpaceIDNLang10):
		cmd.SetExtension(frames.NewIDNLang("de"))
	default:
		cmd.SetExtension(frames.NewIDNCreate("de", "münchen.example"))
	}

	raw, err := client.CreateDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("create idn domain: %w", err)
	}
	resp, data, err := epp.Decode[frames.DomainCreateDataType](raw, nil)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("Domain: %s expires %s\n", data.CreateData.Name, data.CreateData.ExpireDate.Format("2006-01-02"))
	return nil
}

// InfoDomainIDN reads the IDN table recorded for a domain (idn-1.0 registries).
func InfoDomainIDN(client *epp.Client) error {
	cmd := &frames.DomainInfoType{}
	cmd.SetDomain("xn--mnchen-3ya.example")

	raw, err := client.InfoDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("info idn domain: %w", err)
	}
	idn := &frames.IDNInfoDataType{}
	resp, data, err := epp.Decode[frames.DomainInfoDataType](raw, idn)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("Domain: %s table=%s uname=%s\n", data.InfoData.Name, idn.Data.Table, idn.Data.UName)
	return nil
}
