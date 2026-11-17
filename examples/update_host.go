package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// UpdateHost adds and removes glue addresses and statuses.
// RFC 5732 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.5
func UpdateHost(client *epp.Client) error {
	cmd := &frames.HostUpdateType{}
	cmd.SetHost("ns1.example.id")
	cmd.AddAddr(frames.HostAddress{Address: "192.0.2.11", IP: frames.HostIPv4})
	cmd.RemoveAddr(frames.HostAddress{Address: "192.0.2.10", IP: frames.HostIPv4})
	cmd.AddStatus(frames.HostStatus{HostStatusType: frames.HostStatusClientUpdateProhibited})

	raw, err := client.UpdateHost(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("update host: %w", err)
	}
	resp, err := epp.DecodeResponse(raw)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	return nil
}
