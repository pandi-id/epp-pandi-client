package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// InfoDomain retrieves the full record for a domain object.
//
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
//
// Authorisation
//
// Sensitive fields (authInfo, registrant contact details, full nameserver
// list) are returned only to the sponsoring registrar. Non-sponsoring
// registrars may include the domain's <authInfo> to receive the full record;
// without it the server returns a subset of fields.
//
// hosts attribute
//
// The optional hosts attribute on <domain:name> controls which nameserver/
// subordinate-host data appears in the response:
//
//	"all"  — both delegated NS and subordinate hosts (default)
//	"del"  — only delegated NS
//	"sub"  — only subordinate hosts
//	"none" — neither
func InfoDomain(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Build the request ─────────────────────────────────────────────
	frame := &frames.DomainInfoType{}
	frame.SetDomain("example.id")
	// Uncomment to include authInfo when querying a domain you do not sponsor:
	//   frame.SetAuthInfo("s3cur3P@ss")

	printSection("Request XML")
	previewRequest(frame)

	// ─── 2. Send the command ──────────────────────────────────────────────
	raw, err := client.InfoDomain(ctx, frame)
	if err != nil {
		fmt.Printf("InfoDomain transport error: %v\n", err)
		return
	}

	printSection("Response XML")
	printResponse(raw)

	// ─── 3. Parse + validate the response ─────────────────────────────────
	resp, err := parseResponse(raw, &frames.DomainInfoDataType{}, nil)
	if err != nil {
		fmt.Printf("InfoDomain error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)

	// ─── 4. Use the typed result data ─────────────────────────────────────
	d := resp.ResultData.(*frames.DomainInfoDataType).InfoData

	fmt.Println("Domain Object:")
	fmt.Printf("  Name         : %s\n", d.Name)
	fmt.Printf("  ROID         : %s\n", d.ROID)
	fmt.Printf("  Registrant   : %s\n", d.Registrant)
	fmt.Printf("  Sponsor (clID): %s\n", d.ClientID)
	fmt.Printf("  Create ID    : %s\n", d.CreateID)
	if t := formatTimePtr(d.CreateDate); t != "" {
		fmt.Printf("  Created      : %s\n", t)
	}
	if t := formatTimePtr(d.ExpireDate); t != "" {
		fmt.Printf("  Expires      : %s\n", t)
	}
	if t := formatTimePtr(d.UpdateDate); t != "" {
		fmt.Printf("  Last Updated : %s (by %s)\n", t, d.UpdateID)
	}
	if t := formatTimePtr(d.TransferDate); t != "" {
		fmt.Printf("  Transferred  : %s\n", t)
	}
	if d.AuthInfo != nil && d.AuthInfo.Password != "" {
		fmt.Printf("  AuthInfo     : %s\n", d.AuthInfo.Password)
	}

	if len(d.Status) > 0 {
		fmt.Println("Status flags:")
		for _, s := range d.Status {
			fmt.Printf("  • %s\n", s.DomainStatusType)
		}
	}

	if len(d.Contact) > 0 {
		fmt.Println("Contacts:")
		for _, c := range d.Contact {
			fmt.Printf("  %-8s %s\n", c.Type, c.Name)
		}
	}

	if d.NameServer != nil {
		fmt.Println("Delegated nameservers:")
		for _, ho := range d.NameServer.HostObject {
			fmt.Printf("  • %s\n", ho)
		}
		for _, ha := range d.NameServer.HostAttribute {
			fmt.Printf("  • %s", ha.HostName)
			for _, addr := range ha.HostAddress {
				fmt.Printf(" [%s/%s]", addr.Address, addr.IP)
			}
			fmt.Println()
		}
	}

	if len(d.Host) > 0 {
		fmt.Println("Subordinate hosts:")
		for _, h := range d.Host {
			fmt.Printf("  • %s\n", h)
		}
	}
}
