package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// TransferDomainRequest initiates a transfer from the current registrar to this registrar.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
//
// The gaining registrar submits a request with the domain's current authInfo.
// The transfer enters pending state for up to 5 days awaiting losing-registrar action.
func TransferDomainRequest(client *epp.Client) error {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetAuthInfo("currentAuthPass")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetOperation(frames.TransferOpRequest)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("transfer request: %w", err)
	}
	return printTransferResponse(raw)
}

// TransferDomainQuery queries the current transfer status of a domain.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainQuery(client *epp.Client) error {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetAuthInfo("currentAuthPass")
	cmd.SetOperation(frames.TransferOpQuery)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("transfer query: %w", err)
	}
	return printTransferResponse(raw)
}

// TransferDomainApprove approves a pending inbound transfer (losing registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainApprove(client *epp.Client) error {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetOperation(frames.TransferOpApprove)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("transfer approve: %w", err)
	}
	return printTransferResponse(raw)
}

// TransferDomainReject rejects a pending inbound transfer (losing registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainReject(client *epp.Client) error {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetOperation(frames.TransferOpReject)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("transfer reject: %w", err)
	}
	return printTransferResponse(raw)
}

// TransferDomainCancel cancels a pending outbound transfer (gaining registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainCancel(client *epp.Client) error {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetOperation(frames.TransferOpCancel)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("transfer cancel: %w", err)
	}
	return printTransferResponse(raw)
}

func printTransferResponse(raw []byte) error {
	resp, data, err := epp.Decode[frames.DomainTransferDataType](raw, nil)
	if err != nil {
		return err
	}

	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())

	if resp.Code() == frames.CodeSuccess || resp.Code() == frames.CodeSuccessActionPending {
		d := data.TransferData
		fmt.Printf("Domain:   %s\n", d.Name)
		fmt.Printf("Status:   %s\n", d.TransferStatus)
		fmt.Printf("ReqBy:    %s  %s\n", d.RequestingID, d.RequestingDate)
		fmt.Printf("ActBy:    %s  %s\n", d.ActingID, d.ActingDate)
		if d.ExpireDate != "" {
			fmt.Printf("Expires:  %s\n", d.ExpireDate)
		}
	}
	return nil
}
