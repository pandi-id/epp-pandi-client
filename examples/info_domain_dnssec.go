package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// InfoDomainDNSSEC retrieves domain info along with its DNSSEC extension data.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
// RFC 5910 Section 5.1:   https://www.rfc-editor.org/rfc/rfc5910.html#section-5.1
func InfoDomainDNSSEC(client *epp.Client) error {
	cmd := &frames.DomainInfoType{}
	cmd.SetDomain("secureddomain.id")

	raw, err := client.InfoDomain(context.Background(), cmd)
	if err != nil {
		return fmt.Errorf("info domain: %w", err)
	}

	var resp frames.Response
	resp.ResultData = &frames.DomainInfoDataType{}
	resp.Extension = &frames.DNSSECExtensionInfoDataType{}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	fmt.Printf("Result: %d %s\n", resp.Result[0].Code, resp.Result[0].Message)

	d := resp.ResultData.(*frames.DomainInfoDataType).InfoData
	fmt.Printf("Domain:  %s\n", d.Name)
	fmt.Printf("Expires: %v\n", d.ExpireDate)

	ext := resp.Extension.(*frames.DNSSECExtensionInfoDataType).InfoData
	if ext.MaxSignatureLife > 0 {
		fmt.Printf("MaxSigLife: %d\n", ext.MaxSignatureLife)
	}
	fmt.Printf("DS Records:\n")
	for _, ds := range ext.DNSSECData {
		fmt.Printf("  keyTag=%d alg=%d digestType=%d digest=%s\n",
			ds.KeyTag, ds.Algorithm, ds.DigestType, ds.Digest)
	}
	for _, kd := range ext.KeyData {
		fmt.Printf("  flags=%d protocol=%d alg=%d pubKey=%s\n",
			kd.Flags, kd.Protocol, kd.Algorithm, kd.PublicKey)
	}
	return nil
}
