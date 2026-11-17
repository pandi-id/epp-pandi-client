package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// DeleteHost removes a host object. Fails with 2305 while any domain delegates to it.
// RFC 5732 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.2
func DeleteHost(client *epp.Client) error {
	cmd := &frames.HostDeleteType{}
	cmd.SetHost("ns1.example.id")

	raw, err := client.DeleteHost(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("delete host: %w", err)
	}
	resp, err := epp.DecodeResponse(raw)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	return nil
}
