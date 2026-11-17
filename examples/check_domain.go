package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CheckDomain checks availability of one or more domain names.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
func CheckDomain(client *epp.Client) error {
	cmd := &frames.DomainCheckType{}
	cmd.SetMultiDomain([]string{
		"example.id",
		"taken.id",
		"available.id",
	})

	raw, err := client.CheckDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("check domain: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainCheckDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainCheckDataType).CheckData
	for _, cd := range data.CheckDomain {
		avail := "available"
		if !cd.Name.Available {
			avail = "unavailable"
		}
		reason := ""
		if cd.Reason != "" {
			reason = fmt.Sprintf(" (%s)", cd.Reason)
		}
		fmt.Printf("  %-30s %s%s\n", cd.Name.Value, avail, reason)
	}
	return nil
}
