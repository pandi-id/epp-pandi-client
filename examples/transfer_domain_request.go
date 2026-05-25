package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// TransferDomainRequest initiates a transfer from the current registrar to this registrar.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
//
// The gaining registrar submits a request with the domain's current authInfo.
// The transfer enters pending state for up to 5 days awaiting losing-registrar action.
func TransferDomainRequest(client *epp.Client) {
	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetAuthInfo("currentAuthPass")
	frame.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	frame.SetOperation(frames.TransferOpRequest)

	raw, err := client.TransferDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("TransferDomainRequest error: %v\n", err)
		return
	}
	printDomainTransferResponse(raw)
}

// TransferDomainQuery queries the current transfer status of a domain.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainQuery(client *epp.Client) {
	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetAuthInfo("currentAuthPass")
	frame.SetOperation(frames.TransferOpQuery)

	raw, err := client.TransferDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("TransferDomainQuery error: %v\n", err)
		return
	}
	printDomainTransferResponse(raw)
}

// TransferDomainApprove approves a pending inbound transfer (losing registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainApprove(client *epp.Client) {
	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetOperation(frames.TransferOpApprove)

	raw, err := client.TransferDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("TransferDomainApprove error: %v\n", err)
		return
	}
	printDomainTransferResponse(raw)
}

// TransferDomainReject rejects a pending inbound transfer (losing registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainReject(client *epp.Client) {
	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetOperation(frames.TransferOpReject)

	raw, err := client.TransferDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("TransferDomainReject error: %v\n", err)
		return
	}
	printDomainTransferResponse(raw)
}

// TransferDomainCancel cancels a pending outbound transfer (gaining registrar).
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
func TransferDomainCancel(client *epp.Client) {
	frame := &frames.DomainTransferTypeCommand{}
	frame.SetDomain("example.id")
	frame.SetOperation(frames.TransferOpCancel)

	raw, err := client.TransferDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("TransferDomainCancel error: %v\n", err)
		return
	}
	printDomainTransferResponse(raw)
}

func printDomainTransferResponse(raw []byte) {
	resp := &frames.Response{
		ResultData: &frames.DomainTransferDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	// Transfer data is present on codes 1000 (completed) and 1001 (pending).
	if resp.Result[0].Code == 1000 || resp.Result[0].Code == 1001 {
		d := resp.ResultData.(*frames.DomainTransferDataType).TransferData
		fmt.Printf("Domain Name    : %s\n", d.Name)
		fmt.Printf("Transfer Status: %s\n", d.TransferStatus)
		fmt.Printf("Requesting ID  : %s\n", d.RequestingID)
		fmt.Printf("Requesting Date: %s\n", d.RequestingDate)
		fmt.Printf("Acting ID      : %s\n", d.ActingID)
		fmt.Printf("Acting Date    : %s\n", d.ActingDate)
		if d.ExpireDate != "" {
			fmt.Printf("Expire Date    : %s\n", d.ExpireDate)
		}
	}
}
