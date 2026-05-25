package examples

import (
	"context"
	"fmt"
	"time"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// RenewDomain extends the registration period of an existing domain.
//
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
//
// curExpDate is an optimistic-concurrency guard: it MUST exactly match the
// domain's current exDate as known to the server. If the values disagree the
// server returns 2306 (parameter value policy error) so a double-renew
// request from a duplicate / retried client cannot extend the domain twice.
//
// The server may also return 2105 (object is not eligible for renewal) when
// the domain is in a status that blocks renewal, such as pendingDelete.
//
// Common errors
//
//	2105 Object is not eligible for renewal
//	2306 Parameter value policy error — curExpDate mismatch
func RenewDomain(client *epp.Client) {
	ctx := context.Background()

	// curExpDate must match the server's current exDate (date only — UTC).
	curExpDate, err := time.Parse("2006-01-02", "2026-01-15")
	if err != nil {
		fmt.Printf("parse date error: %v\n", err)
		return
	}

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainRenewType{}
	frame.SetDomain("example.id")
	frame.SetExpDate(curExpDate)
	frame.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.RenewDomain(ctx, frame)
	if err != nil {
		fmt.Printf("RenewDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.DomainRenewDataType{}, nil)
	if err != nil {
		fmt.Printf("RenewDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	data := resp.ResultData.(*frames.DomainRenewDataType).RenewData
	fmt.Println("Domain Renewed:")
	fmt.Printf("  Name        : %s\n", data.Name)
	fmt.Printf("  New Expires : %s\n", formatTime(data.ExpireDate))
}
