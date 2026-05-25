package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckDomain checks the availability of one or more domain names.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
func CheckDomain(client *epp.Client) {
	frame := &frames.DomainCheckType{}
	frame.SetMultiDomain([]string{"example.id", "taken.id", "available.id"})

	raw, err := client.CheckDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("CheckDomain error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainChekDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	checkData := resp.ResultData.(*frames.DomainChekDataType).CheckData.CheckDomain
	for _, cd := range checkData {
		status := "available"
		if !cd.Name.Available {
			status = "NOT available"
		}
		fmt.Printf("  %-30s %s", cd.Name.Value, status)
		if cd.Reason != "" {
			fmt.Printf(" — %s", cd.Reason)
		}
		fmt.Println()
	}
}
