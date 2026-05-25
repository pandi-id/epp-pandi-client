package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// DeleteDomain submits a domain delete request.
// RFC 5731 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.2
//
// Note: deletion may not be immediate; the domain typically enters a
// pendingDelete / redemptionPeriod grace period per RFC 3915.
func DeleteDomain(client *epp.Client) {
	frame := &frames.DomainDeleteType{}
	frame.SetDomain("example.id")

	raw, err := client.DeleteDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("DeleteDomain error: %v\n", err)
		return
	}

	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)
}
