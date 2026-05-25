package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// InfoDomainDNSSEC retrieves domain info along with its DNSSEC extension data.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
// RFC 5910 Section 5.1:   https://www.rfc-editor.org/rfc/rfc5910.html#section-5.1
func InfoDomainDNSSEC(client *epp.Client) {
	frame := &frames.DomainInfoType{}
	frame.SetDomain("secureddomain.id")

	raw, err := client.InfoDomain(context.Background(), frame)
	if err != nil {
		fmt.Printf("InfoDomainDNSSEC error: %v\n", err)
		return
	}

	resp := &frames.Response{
		ResultData: &frames.DomainInfoDataType{},
		Extension:  &frames.DNSSECExtensionInfoDataType{},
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
	if d.CreateDate != nil {
		fmt.Printf("Created Date   : %s\n", d.CreateDate.Format("2006-01-02T15:04:05Z"))
	}
	if d.ExpireDate != nil {
		fmt.Printf("Expire Date    : %s\n", d.ExpireDate.Format("2006-01-02T15:04:05Z"))
	}

	ext := resp.Extension.(*frames.DNSSECExtensionInfoDataType).InfoData
	if ext.MaxSignatureLife > 0 {
		fmt.Printf("Max Sig Life   : %d seconds\n", ext.MaxSignatureLife)
	}

	if len(ext.DNSSECData) > 0 {
		fmt.Println("DS Records:")
		for _, ds := range ext.DNSSECData {
			fmt.Printf("  keyTag=%-6d alg=%-3d digestType=%-2d digest=%s\n",
				ds.KeyTag, ds.Algorithm, ds.DigestType, ds.Digest)
		}
	}

	if len(ext.KeyData) > 0 {
		fmt.Println("Key Data:")
		for _, kd := range ext.KeyData {
			fmt.Printf("  flags=%-5d protocol=%-3d alg=%-3d pubKey=%s\n",
				kd.Flags, kd.Protocol, kd.Algorithm, kd.PublicKey)
		}
	}
}
