package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CheckHost checks whether host names are available for creation.
// RFC 5732 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.1
func CheckHost(client *epp.Client) error {
	cmd := &frames.HostCheckType{}
	cmd.SetMultiHost([]string{"ns1.example.id", "ns2.example.id"})

	raw, err := client.CheckHost(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("check host: %w", err)
	}

	resp, data, err := epp.Decode[frames.HostCheckDataType](raw, nil)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	for _, cd := range data.CheckData.Name {
		fmt.Printf("  %-30s available=%v %s\n", cd.Name.Value, cd.Name.Available, cd.Reason)
	}
	return nil
}
