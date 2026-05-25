package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// InfoDomain retrieves detailed information about a domain object.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
func InfoDomain(client *epp.Client) {
	frame := &frames.DomainInfoType{}
	frame.SetDomain("example.id")
	// frame.SetAuthInfo("s3cur3P@ss") // optional: include authInfo to retrieve full data

	raw, err := client.InfoDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("InfoDomain error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainInfoDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	d := resp.ResultData.(*frames.DomainInfoDataType).InfoData
	fmt.Printf("Domain Name    : %s\n", d.Name)
	fmt.Printf("ROID           : %s\n", d.ROID)
	fmt.Printf("Registrant     : %s\n", d.Registrant)
	fmt.Printf("Client ID      : %s\n", d.ClientID)
	fmt.Printf("Create ID      : %s\n", d.CreateID)
	if d.CreateDate != nil {
		fmt.Printf("Created Date   : %s\n", d.CreateDate.Format("2006-01-02T15:04:05Z"))
	}
	if d.ExpireDate != nil {
		fmt.Printf("Expire Date    : %s\n", d.ExpireDate.Format("2006-01-02T15:04:05Z"))
	}
	if d.UpdateDate != nil {
		fmt.Printf("Updated Date   : %s\n", d.UpdateDate.Format("2006-01-02T15:04:05Z"))
	}
	if d.TransferDate != nil {
		fmt.Printf("Transfer Date  : %s\n", d.TransferDate.Format("2006-01-02T15:04:05Z"))
	}
	if d.AuthInfo != nil && d.AuthInfo.Password != "" {
		fmt.Printf("Auth Info      : %s\n", d.AuthInfo.Password)
	}

	fmt.Println("Status:")
	for _, s := range d.Status {
		fmt.Printf("  %s\n", s.DomainStatusType)
	}

	fmt.Println("Contacts:")
	for _, c := range d.Contact {
		fmt.Printf("  %-10s %s\n", c.Type, c.Name)
	}

	if d.NameServer != nil {
		fmt.Println("Nameservers:")
		for _, ho := range d.NameServer.HostObject {
			fmt.Printf("  %s\n", ho)
		}
		for _, ha := range d.NameServer.HostAttribute {
			fmt.Printf("  %s", ha.HostName)
			for _, addr := range ha.HostAddress {
				fmt.Printf(" [%s/%s]", addr.Address, addr.IP)
			}
			fmt.Println()
		}
	}

	if len(d.Host) > 0 {
		fmt.Println("Subordinate Hosts:")
		for _, h := range d.Host {
			fmt.Printf("  %s\n", h)
		}
	}
}
