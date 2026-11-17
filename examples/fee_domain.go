package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// FeeCheckDomain asks the registry to quote the create fee for each name
// before registering, so premium pricing is never a surprise.
// RFC 8748 Section 5.1.1: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.1.1
//
// Set frames.FeeNamespace = frames.NameSpaceFee021 if the registry only
// advertises the draft namespace in its greeting.
func FeeCheckDomain(client *epp.Client) error {
	cmd := &frames.DomainCheckType{}
	cmd.SetMultiDomain([]string{"premium.id", "example.id"})
	cmd.SetExtension(frames.NewFeeCheck("IDR", frames.FeeCommandCreate,
		&frames.Period{Value: 1, Unit: frames.PeriodUnitYear}))

	raw, err := client.CheckDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("fee check: %w", err)
	}

	fees := &frames.FeeCheckDataType{}
	resp, data, err := epp.Decode[frames.DomainCheckDataType](raw, fees)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	for _, cd := range data.CheckData.CheckDomain {
		fmt.Printf("  %-20s available=%v\n", cd.Name.Value, cd.Name.Available)
	}
	for _, cd := range fees.CheckData.CD {
		if cd.Reason != "" {
			fmt.Printf("  %-20s no quote: %s\n", cd.ObjectID, cd.Reason)
			continue
		}
		currency := cd.Currency
		if currency == "" {
			currency = fees.CheckData.Currency
		}
		for _, c := range cd.Commands {
			total, _ := c.Total()
			fmt.Printf("  %-20s %-8s %s %.2f (%s)\n", cd.ObjectID, c.Name, currency, total, c.Class)
		}
	}
	return nil
}

// CreateDomainWithFee registers a premium domain while acknowledging the
// quoted fee; the server rejects the command if the fee no longer matches.
// RFC 8748 Section 5.2.1: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.2.1
func CreateDomainWithFee(client *epp.Client) error {
	cmd := &frames.DomainCreateType{}
	cmd.SetDomain("premium.id")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetRegistrant("contact-reg-001")
	cmd.AddContact(frames.Contact{Name: "contact-adm-001", Type: frames.ContactTypeAdmin})
	cmd.AddContact(frames.Contact{Name: "contact-tec-001", Type: frames.ContactTypeTech})
	cmd.AddContact(frames.Contact{Name: "contact-bil-001", Type: frames.ContactTypeBilling})
	cmd.SetAuthInfo("s3cur3P@ss")
	cmd.AddHostObj("ns1.example.id")
	cmd.AddHostObj("ns2.example.id")
	cmd.SetExtension(frames.FeeCreateExtensionType{
		FeeTransform: frames.NewFeeAck("IDR", 5000000, "Registration Fee"),
	})

	raw, err := client.CreateDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("create domain with fee: %w", err)
	}

	fee := &frames.FeeCreateDataType{}
	resp, data, err := epp.Decode[frames.DomainCreateDataType](raw, fee)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("Domain:  %s expires %s\n", data.CreateData.Name, data.CreateData.ExpireDate.Format("2006-01-02"))
	for _, f := range fee.CreateData.Fees {
		fmt.Printf("Charged: %s %s (%s)\n", fee.CreateData.Currency, f.Amount, f.Description)
	}
	if fee.CreateData.Balance != "" {
		fmt.Printf("Balance: %s %s\n", fee.CreateData.Currency, fee.CreateData.Balance)
	}
	return nil
}

// RestoreDomainWithFee sends the RGP restore request together with the
// restore-fee acknowledgement in the same <extension> block.
// RFC 3915 Section 3.1 + RFC 8748 Section 5.2.5.
func RestoreDomainWithFee(client *epp.Client) error {
	cmd := frames.NewDomainRestore("example.id")
	cmd.AddExtension(frames.FeeUpdateExtensionType{
		FeeTransform: frames.NewFeeAck("IDR", 2500000, "Restore Fee"),
	})

	raw, err := client.RestoreDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("restore with fee: %w", err)
	}
	resp, err := epp.DecodeResponse(raw)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	return nil
}
