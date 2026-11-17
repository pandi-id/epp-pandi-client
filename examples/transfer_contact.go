package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// TransferContact requests transfer of a contact using its authInfo.
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
func TransferContact(client *epp.Client) error {
	cmd := frames.NewContactTransfer(frames.TransferOpRequest, "contact-001", "c0ntactP@ss")

	raw, err := client.TransferContact(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("transfer contact: %w", err)
	}

	resp, data, err := epp.Decode[frames.ContactTransferDataType](raw, nil)
	if err != nil {
		return err
	}
	td := data.TransferData
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("Contact: %s status=%s requested by %s on %s\n", td.Name, td.TransferStatus, td.RequestingID, td.RequestingDate.Format("2006-01-02"))
	return nil
}
