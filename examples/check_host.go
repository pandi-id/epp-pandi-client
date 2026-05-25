package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckHost queries availability of one or more host (nameserver) names.
//
// RFC 5732 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.1
//
// Host names are fully-qualified DNS names. A host is "available" when the
// registry has no record of it; once created, the same name cannot be
// created again until deleted (RFC 5732 §3.2.2 — note that a host linked to
// any domain cannot be deleted).
//
// In-bailiwick vs out-of-bailiwick
//
// PANDI considers a host in-bailiwick if its name falls under any .id zone.
// In-bailiwick hosts MUST carry at least one glue IP address (RFC 5732 §1.1);
// out-of-bailiwick hosts MUST NOT.
func CheckHost(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.HostCheckType{}
	frame.SetMultiHost([]string{"ns1.pandi.id", "ns1.ayam.id", "ns2.example.id"})

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.CheckHost(ctx, frame)
	if err != nil {
		fmt.Printf("CheckHost transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.HostCheckDataType{}, nil)
	if err != nil {
		fmt.Printf("CheckHost error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	checkData := resp.ResultData.(*frames.HostCheckDataType).CheckData.Name
	fmt.Println("Availability:")
	for _, cd := range checkData {
		status := "AVAILABLE"
		if !cd.Name.Available {
			status = "TAKEN"
		}
		line := fmt.Sprintf("  %-30s %s", cd.Name.Value, status)
		if cd.Reason != "" {
			line += " — " + cd.Reason
		}
		fmt.Println(line)
	}
}
