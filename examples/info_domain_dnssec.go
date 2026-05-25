package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// InfoDomainDNSSEC fetches a domain info response and decodes the secDNS
// extension data that accompanies it.
//
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
// RFC 5910 Section 5.1:   https://www.rfc-editor.org/rfc/rfc5910.html#section-5.1
//
// The DNSSEC extension may carry EITHER DS records (<dsData>) OR raw
// DNSKEY data (<keyData>), depending on the registry's policy. RFC 5910
// §2.2 requires the two to be mutually exclusive in a single message.
//
// The optional maxSigLife element bounds the cache lifetime of RRSIG
// records the registry will publish for the delegation.
func InfoDomainDNSSEC(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	// The same <domain:info> command returns DNSSEC extension data automatically
	// when the domain has DS records and the secDNS-1.1 extension was declared
	// in the client's <login> svcExtension list.
	frame := &frames.DomainInfoType{}
	frame.SetDomain("secureddomain.id")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.InfoDomain(ctx, frame)
	if err != nil {
		fmt.Printf("InfoDomainDNSSEC transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	// Two typed destinations are supplied: one for <resData> (domain info)
	// and one for <extension> (secDNS info).
	resp, err := parseResponse(raw,
		&frames.DomainInfoDataType{},
		&frames.DNSSECExtensionInfoDataType{},
	)
	if err != nil {
		fmt.Printf("InfoDomainDNSSEC error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result + extension data ─────────────────────────
	d := resp.ResultData.(*frames.DomainInfoDataType).InfoData
	fmt.Println("Domain Object:")
	fmt.Printf("  Name       : %s\n", d.Name)
	fmt.Printf("  ROID       : %s\n", d.ROID)
	fmt.Printf("  Registrant : %s\n", d.Registrant)
	fmt.Printf("  Sponsor    : %s\n", d.ClientID)
	if t := formatTimePtr(d.CreateDate); t != "" {
		fmt.Printf("  Created    : %s\n", t)
	}
	if t := formatTimePtr(d.ExpireDate); t != "" {
		fmt.Printf("  Expires    : %s\n", t)
	}

	ext, ok := resp.Extension.(*frames.DNSSECExtensionInfoDataType)
	if !ok {
		fmt.Println("No DNSSEC extension present in response.")
		return
	}
	infoData := ext.InfoData
	fmt.Println("DNSSEC Data:")
	if infoData.MaxSignatureLife > 0 {
		fmt.Printf("  maxSigLife : %d seconds\n", infoData.MaxSignatureLife)
	}

	if len(infoData.DNSSECData) > 0 {
		fmt.Println("  DS records:")
		for _, ds := range infoData.DNSSECData {
			fmt.Printf("    keyTag=%-6d alg=%-3d digestType=%-2d digest=%s\n",
				ds.KeyTag, ds.Algorithm, ds.DigestType, ds.Digest)
		}
	}

	if len(infoData.KeyData) > 0 {
		fmt.Println("  Key records:")
		for _, kd := range infoData.KeyData {
			fmt.Printf("    flags=%-5d protocol=%-3d alg=%-3d pubKey=%s\n",
				kd.Flags, kd.Protocol, kd.Algorithm, kd.PublicKey)
		}
	}

	if len(infoData.DNSSECData) == 0 && len(infoData.KeyData) == 0 {
		fmt.Println("  (no DS or key data — domain is not currently DNSSEC-signed)")
	}
}
