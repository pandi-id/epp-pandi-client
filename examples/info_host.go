package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// InfoHost retrieves a host object.
// RFC 5732 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.2
func InfoHost(client *epp.Client) error {
	cmd := &frames.HostInfoType{}
	cmd.SetHost("ns1.example.id")

	raw, err := client.InfoHost(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("info host: %w", err)
	}

	resp, data, err := epp.Decode[frames.HostInfoDataType](raw, nil)
	if err != nil {
		return err
	}
	d := data.InfoData
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("Name:    %s\nROID:    %s\nSponsor: %s\nCreated: %s\n", d.Name, d.ROID, d.ClientID, d.CreateDate.Format("2006-01-02"))
	for _, a := range d.Address {
		fmt.Printf("Addr:    %s (%s)\n", a.Address, a.IP)
	}
	for _, s := range d.Status {
		fmt.Printf("Status:  %s\n", s.HostStatusType)
	}
	return nil
}
