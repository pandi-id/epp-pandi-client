package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CheckContact checks whether contact IDs are available for creation.
// RFC 5733 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.1
func CheckContact(client *epp.Client) error {
	cmd := &frames.ContactCheckType{}
	cmd.SetMultiContact([]string{"contact-001", "contact-002"})

	raw, err := client.CheckContact(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("check contact: %w", err)
	}

	resp, data, err := epp.Decode[frames.ContactCheckDataType](raw, nil)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	for _, cd := range data.CheckData.Name {
		fmt.Printf("  %-20s available=%v %s\n", cd.Name.Value, cd.Name.Available, cd.Reason)
	}
	return nil
}
