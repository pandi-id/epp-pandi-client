package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// CreateHost creates a nameserver object with IPv4 and IPv6 glue.
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
//
// Glue addresses are required only for hosts under a domain this registry
// manages (e.g. ns1.example.id under .id); omit them for external hosts.
func CreateHost(client *epp.Client) error {
	cmd := &frames.HostCreateType{}
	cmd.SetHost("ns1.example.id")
	cmd.AddAddr(frames.HostAddress{Address: "192.0.2.10", IP: frames.HostIPv4})
	cmd.AddAddr(frames.HostAddress{Address: "2001:db8::10", IP: frames.HostIPv6})

	raw, err := client.CreateHost(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("create host: %w", err)
	}

	resp, data, err := epp.Decode[frames.HostCreateDataType](raw, nil)
	if err != nil {
		return err
	}
	fmt.Printf("Result: %d %s\n", resp.Code(), resp.Message())
	fmt.Printf("Host: %s created %s\n", data.CreateData.Name, data.CreateData.CreateDate.Format("2006-01-02"))
	return nil
}
