package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// InfoDomain retrieves detailed information about a domain object.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
func InfoDomain(client *epp.Client) error {
	cmd := &frames.DomainInfoType{}
	cmd.SetDomain("example.id")

	raw, err := client.InfoDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("info domain: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainInfoDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	d := resp.ResultData.(*frames.DomainInfoDataType).InfoData
	fmt.Printf("Name:       %s\n", d.Name)
	fmt.Printf("ROID:       %s\n", d.ROID)
	fmt.Printf("Registrant: %s\n", d.Registrant)
	fmt.Printf("Client ID:  %s\n", d.ClientID)
	if d.CreateDate != nil {
		fmt.Printf("Created:    %s\n", d.CreateDate.Format("2006-01-02"))
	}
	if d.ExpireDate != nil {
		fmt.Printf("Expires:    %s\n", d.ExpireDate.Format("2006-01-02"))
	}
	if d.UpdateDate != nil {
		fmt.Printf("Updated:    %s\n", d.UpdateDate.Format("2006-01-02"))
	}

	fmt.Printf("Status:\n")
	for _, s := range d.Status {
		fmt.Printf("  %s\n", s.DomainStatusType)
	}

	fmt.Printf("Contacts:\n")
	for _, c := range d.Contact {
		fmt.Printf("  %-8s %s\n", c.Type, c.Name)
	}

	if d.NameServer != nil {
		fmt.Printf("Nameservers:\n")
		for _, ho := range d.NameServer.HostObject {
			fmt.Printf("  %s\n", ho)
		}
		for _, ha := range d.NameServer.HostAttribute {
			fmt.Printf("  %s", ha.HostName)
			for _, addr := range ha.HostAddress {
				fmt.Printf(" [%s]", addr.Address)
			}
			fmt.Println()
		}
	}
	return nil
}
