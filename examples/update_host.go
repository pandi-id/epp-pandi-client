package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// UpdateHost modifies the attributes of an existing host object.
// RFC 5732 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.5
func UpdateHost(client *epp.Client) {
	frame := &frames.HostUpdateType{}
	frame.SetHost("ns4.bejak.id")

	// Add a new IPv4 address
	frame.AddAddr(frames.HostAddress{Address: "127.0.0.1", IP: frames.HostIPv4})
	// Remove an existing IPv6 address
	frame.RemoveAddr(frames.HostAddress{Address: "2001:db8:85a3::8a2e:370:7334", IP: frames.HostIPv6})

	// Add / remove status flags (optional)
	frame.AddStatus(frames.HostStatus{
		Status:         "clientUpdateProhibited",
		HostStatusType: frames.HostStatusClientUpdateProhibited,
	})
	frame.RemoveStatus(frames.HostStatus{
		Status:         "pendingDelete",
		HostStatusType: frames.HostStatusPendingDelete,
	})

	// Rename the host
	frame.ChangeHost("ns1.bejak.id")

	raw, err := client.UpdateHost(context.Background(), frame)
	if err != nil {
		fmt.Printf("UpdateHost error: %v\n", err)
		return
	}

	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)
}
