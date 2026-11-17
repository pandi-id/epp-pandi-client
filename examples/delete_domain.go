package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// DeleteDomain submits a domain delete request.
// RFC 5731 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.2
//
// Note: deletion may not be immediate; the domain typically enters a
// pendingDelete / redemptionPeriod grace period per RFC 3915.
func DeleteDomain(client *epp.Client) error {
	cmd := &frames.DomainDeleteType{}
	cmd.SetDomain("example.id")

	raw, err := client.DeleteDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("delete domain: %w", err)
	}

	var resp frames.Response
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)
	return nil
}
