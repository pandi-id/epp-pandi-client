package examples

import (
	"context"
	"encoding/xml"
	"fmt"
	"time"

	"github.com/al0fayz/epp-pandi-client/v2/epp"
	"github.com/al0fayz/epp-pandi-client/v2/frames"
)

// RenewDomain extends the registration period of an existing domain.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
//
// curExpDate must match the domain's current expiry date exactly; the registry
// uses it as an optimistic-concurrency guard against duplicate renew requests.
func RenewDomain(client *epp.Client) error {
	curExpDate, err := time.Parse("2006-01-02", "2026-01-15")
	if err != nil {
		return fmt.Errorf("parse date: %w", err)
	}

	cmd := &frames.DomainRenewType{}
	cmd.SetDomain("example.id")
	cmd.SetExpDate(curExpDate)
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})

	raw, err := client.RenewDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("renew domain: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainRenewDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	data := resp.ResultData.(*frames.DomainRenewDataType).RenewData
	fmt.Printf("Domain:     %s\n", data.Name)
	fmt.Printf("New expiry: %s\n", data.ExpireDate.Format("2006-01-02"))
	return nil
}
