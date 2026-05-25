package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// InfoHost retrieves detailed information about a host (nameserver) object.
// RFC 5732 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.2
func InfoHost(client *epp.Client) {
	frame := &frames.HostInfoType{}
	frame.SetHost("ns1.pandi.id")

	raw, err := client.InfoHost(context.Background(), frame)
	if err != nil {
		fmt.Printf("InfoHost error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.HostInfoDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	d := resp.ResultData.(*frames.HostInfoDataType).InfoData
	fmt.Printf("Host Name      : %s\n", d.Name)
	fmt.Printf("ROID           : %s\n", d.ROID)
	fmt.Printf("Client ID      : %s\n", d.ClientID)
	fmt.Printf("Create ID      : %s\n", d.CreateID)
	fmt.Printf("Created Date   : %s\n", d.CreateDate.Format("2006-01-02T15:04:05Z"))
	if !d.UpdateDate.IsZero() {
		fmt.Printf("Updated Date   : %s\n", d.UpdateDate.Format("2006-01-02T15:04:05Z"))
	}

	fmt.Println("Status:")
	for _, s := range d.Status {
		fmt.Printf("  %s\n", s.HostStatusType)
	}

	fmt.Println("Addresses:")
	for _, addr := range d.Address {
		fmt.Printf("  %-15s (%s)\n", addr.Address, addr.IP)
	}
}
