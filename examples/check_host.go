package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckHost checks the availability of one or more host (nameserver) names.
// RFC 5732 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.1
func CheckHost(client *epp.Client) {
	frame := &frames.HostCheckType{}
	frame.SetMultiHost([]string{"ns1.pandi.id", "ns1.ayam.id", "ns2.example.id"})

	raw, err := client.CheckHost(context.Background(), frame)
	if err != nil {
		fmt.Printf("CheckHost error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.HostCheckDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	checkData := resp.ResultData.(*frames.HostCheckDataType).CheckData.Name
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
