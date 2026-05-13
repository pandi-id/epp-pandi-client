package examples

import (
	"context"
	"encoding/xml"
	"fmt"
	"log"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckDomain checks availability of one or more domain names.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
func CheckDomain(client *epp.Client) {
	cmd := &frames.DomainCheckType{}
	cmd.SetMultiDomain([]string{
		"example.id",
		"taken.id",
		"available.id",
	})

	raw, err := client.CheckDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("check domain: %v", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainChekDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	data := resp.ResultData.(*frames.DomainChekDataType).CheckData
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
}
