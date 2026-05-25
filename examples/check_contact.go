package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CheckContact checks the availability of one or more contact IDs.
// RFC 5733 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.1
func CheckContact(client *epp.Client) {
	frame := &frames.ContactCheckType{}
	frame.SetMultiContact([]string{"hello", "ayam-goreng", "example-123456"})

	raw, err := client.CheckContact(context.Background(), frame)
	if err != nil {
		fmt.Printf("CheckContact error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.ContactCheckDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	checkData := resp.ResultData.(*frames.ContactCheckDataType).CheckData.Name
	for _, cd := range checkData {
		status := "available"
		if !cd.Name.Available {
			status = "NOT available"
		}
		fmt.Printf("  %-25s %s", cd.Name.Value, status)
		if cd.Reason != "" {
			fmt.Printf(" — %s", cd.Reason)
		}
		fmt.Println()
	}
}
