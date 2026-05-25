package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// InfoHost retrieves the full record for a host (nameserver) object.
//
// RFC 5732 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.2
//
// Status "linked"
//
// The "linked" status indicates the host is currently associated with at
// least one domain object. A linked host cannot be deleted; the caller must
// first remove the host from every domain that references it (via
// UpdateDomain) before retrying DeleteHost.
func InfoHost(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.HostInfoType{}
	frame.SetHost("ns1.pandi.id")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.InfoHost(ctx, frame)
	if err != nil {
		fmt.Printf("InfoHost transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.HostInfoDataType{}, nil)
	if err != nil {
		fmt.Printf("InfoHost error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	d := resp.ResultData.(*frames.HostInfoDataType).InfoData
	fmt.Println("Host Object:")
	fmt.Printf("  Name         : %s\n", d.Name)
	fmt.Printf("  ROID         : %s\n", d.ROID)
	fmt.Printf("  Sponsor      : %s\n", d.ClientID)
	fmt.Printf("  Create ID    : %s\n", d.CreateID)
	fmt.Printf("  Created      : %s\n", formatTime(d.CreateDate))
	if t := formatTime(d.UpdateDate); t != "" {
		fmt.Printf("  Last Updated : %s (by %s)\n", t, d.UpdateID)
	}
	if t := formatTime(d.TransferDate); t != "" {
		fmt.Printf("  Transferred  : %s\n", t)
	}

	if len(d.Status) > 0 {
		fmt.Println("Status flags:")
		for _, s := range d.Status {
			fmt.Printf("  • %s\n", s.HostStatusType)
		}
	}

	if len(d.Address) > 0 {
		fmt.Println("Glue addresses:")
		for _, addr := range d.Address {
			fmt.Printf("  • %-39s (%s)\n", addr.Address, addr.IP)
		}
	} else {
		fmt.Println("Glue addresses: (none — out-of-bailiwick host)")
	}
}
