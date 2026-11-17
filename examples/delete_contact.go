package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// DeleteContact removes a contact object. Fails with 2305 if any domain still references it.
// RFC 5733 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.2
func DeleteContact(client *epp.Client) error {
	cmd := &frames.ContactDeleteType{}
	cmd.SetContactID("contact-001")

	raw, err := client.DeleteContact(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("delete contact: %w", err)
	}
	resp, err := epp.DecodeResponse(raw)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	return nil
}
