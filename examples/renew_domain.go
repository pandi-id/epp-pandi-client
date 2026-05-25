package examples

import (
	"context"
	"encoding/xml"
	"fmt"
	"time"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// RenewDomain extends the registration period of an existing domain.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
//
// curExpDate must match the domain's current expiry date exactly; the registry
// uses it as an optimistic-concurrency guard against duplicate renew requests.
func RenewDomain(client *epp.Client) {
	curExpDate, err := time.Parse("2006-01-02", "2026-01-15")
	if err != nil {
		fmt.Printf("parse date error: %v\n", err)
		return
	}

	frame := &frames.DomainRenewType{}
	frame.SetDomain("example.id")
	frame.SetExpDate(curExpDate)
	frame.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})

	raw, err := client.RenewDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("RenewDomain error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainRenewDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainRenewDataType).RenewData
	fmt.Printf("Domain Name    : %s\n", data.Name)
	fmt.Printf("New Expire Date: %s\n", data.ExpireDate.Format("2006-01-02T15:04:05Z"))
}
