package examples

import (
	"context"
	"encoding/xml"
	"fmt"
	"log"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// TransferDomainRequest initiates a transfer from the current registrar to this registrar.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
//
// The gaining registrar submits a request with the domain's current authInfo.
// The transfer enters pending state for up to 5 days awaiting losing-registrar action.
func TransferDomainRequest(client *epp.Client) {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetAuthInfo("currentAuthPass")
	cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	cmd.SetOperation(frames.TransferOpRequest)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("transfer request: %v", err)
	}
	printTransferResponse(raw)
}

// TransferDomainQuery queries the current transfer status of a domain.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainQuery(client *epp.Client) {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetAuthInfo("currentAuthPass")
	cmd.SetOperation(frames.TransferOpQuery)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("transfer query: %v", err)
	}
	printTransferResponse(raw)
}

// TransferDomainApprove approves a pending inbound transfer (losing registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainApprove(client *epp.Client) {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetOperation(frames.TransferOpApprove)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("transfer approve: %v", err)
	}
	printTransferResponse(raw)
}

// TransferDomainReject rejects a pending inbound transfer (losing registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainReject(client *epp.Client) {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetOperation(frames.TransferOpReject)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("transfer reject: %v", err)
	}
	printTransferResponse(raw)
}

// TransferDomainCancel cancels a pending outbound transfer (gaining registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainCancel(client *epp.Client) {
	cmd := &frames.DomainTransferTypeCommand{}
	cmd.SetDomain("example.id")
	cmd.SetOperation(frames.TransferOpCancel)

	raw, err := client.TransferDomain(context.Background(), cmd)
	if err != nil {
		log.Fatalf("transfer cancel: %v", err)
	}
	printTransferResponse(raw)
}

func printTransferResponse(raw []byte) {
	var resp frames.Response
	resp.ResultData = &frames.DomainTransferDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	if resp.Result[0].Code == 1000 || resp.Result[0].Code == 1001 {
		d := resp.ResultData.(*frames.DomainTransferDataType).TransferData
		fmt.Printf("Domain:   %s\n", d.Name)
		fmt.Printf("Status:   %s\n", d.TransferStatus)
		fmt.Printf("ReqBy:    %s  %s\n", d.RequestingID, d.RequestingDate)
		fmt.Printf("ActBy:    %s  %s\n", d.ActingID, d.ActingDate)
		if d.ExpireDate != "" {
			fmt.Printf("Expires:  %s\n", d.ExpireDate)
		}
	}
}
