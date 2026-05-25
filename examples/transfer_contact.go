package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// TransferContact requests a transfer of a contact object to the requesting registrar.
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
func TransferContact(client *epp.Client) {
	frame := &frames.ContactTransferType{
		Transfer: frames.ContactTransfer{
			Name: "hello123s",
			AuthInfo: &frames.AuthInfo{
				Password: "pandi123",
			},
		},
	}

	raw, err := client.TransferContact(context.Background(), frame)
	if err != nil {
		fmt.Printf("TransferContact error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.ContactTransferDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	d := resp.ResultData.(*frames.ContactTransferDataType).TransferData
	fmt.Printf("Contact ID     : %s\n", d.Name)
	fmt.Printf("Transfer Status: %s\n", d.TransferStatus)
	fmt.Printf("Requesting ID  : %s\n", d.RequestingID)
	fmt.Printf("Requesting Date: %s\n", d.RequestingDate.Format("2006-01-02T15:04:05Z"))
	fmt.Printf("Acting ID      : %s\n", d.ActingID)
	fmt.Printf("Acting Date    : %s\n", d.ActingDate.Format("2006-01-02T15:04:05Z"))
}
