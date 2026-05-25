package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// CreateHost registers a new host (nameserver) object.
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
func CreateHost(client *epp.Client) {
	frame := &frames.HostCreateType{}
	frame.SetHost("ns3.bejak.id")
	frame.AddAddr(frames.HostAddress{Address: "45.10.10.100", IP: frames.HostIPv4})
	frame.AddAddr(frames.HostAddress{Address: "2001:db8:85a3::8a2e:370:7334", IP: frames.HostIPv6})

	raw, err := client.CreateHost(context.Background(), frame)
	if err != nil {
		fmt.Printf("CreateHost error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.HostCreateDataType{},
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)

	data := resp.ResultData.(*frames.HostCreateDataType).CreateData
	fmt.Printf("Host Name      : %s\n", data.Name)
	fmt.Printf("Created Date   : %s\n", data.CreateDate.Format("2006-01-02T15:04:05Z"))
}
