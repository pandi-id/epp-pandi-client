package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// Greeting sends an EPP <hello/> command and pretty-prints the server greeting.
//
// RFC 5730 Section 2.4:    https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4    (greeting)
// RFC 5730 Section 2.9.2.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.2.1 (hello)
//
// Greeting vs response
//
// The greeting is a server-initiated <greeting> element, not a <response>,
// so it is NOT parsed through frames.Response. The frames.Greeting struct
// models the greeting envelope explicitly.
//
// What the greeting tells you
//
//   svID         — server identity / banner
//   svDate       — current server time (helps detect clock skew)
//   svcMenu      — protocol version, supported languages, supported object
//                  namespaces, and extension URIs the server advertises
//   dcp          — Data Collection Policy describing how the server handles
//                  registrant PII
//
// Clients should declare in their <login> svcExtension every extURI they
// intend to use during the session, drawn from svcMenu.svcExtension above.
func Greeting(client *epp.Client) {
	ctx := context.Background()

	// ─── 1. Send the hello ────────────────────────────────────────────────
	// No frame is built — <hello/> has no body. The client wraps it for us.
	raw, err := client.Hello(ctx)
	if err != nil {
		fmt.Printf("Greeting transport error: %v\n", err)
		return
	}

	printSection("Response XML (greeting)")
	printResponse(raw)

	// ─── 2. Parse the greeting envelope ───────────────────────────────────
	greet := &frames.Greeting{}
	if err := xml.Unmarshal(raw, greet); err != nil {
		fmt.Printf("Greeting parse error: %v\n", err)
		return
	}

	// ─── 3. Display the parsed greeting ───────────────────────────────────
	printSection("Parsed Greeting")
	fmt.Printf("Server ID    : %s\n", greet.ServerName)
	fmt.Printf("Server Time  : %s\n", greet.ServerDate.Format("2006-01-02T15:04:05Z"))

	if len(greet.ServiceMenu.Versions) > 0 {
		fmt.Printf("Versions     : %v\n", greet.ServiceMenu.Versions)
	}
	if len(greet.ServiceMenu.Languages) > 0 {
		fmt.Printf("Languages    : %v\n", greet.ServiceMenu.Languages)
	}
	if len(greet.ServiceMenu.ObjectURIs) > 0 {
		fmt.Println("Object URIs:")
		for _, uri := range greet.ServiceMenu.ObjectURIs {
			fmt.Printf("  • %s\n", uri)
		}
	}
	if greet.ServiceMenu.Extensions != nil && len(greet.ServiceMenu.Extensions.ExtURIs) > 0 {
		fmt.Println("Extension URIs:")
		for _, uri := range greet.ServiceMenu.Extensions.ExtURIs {
			fmt.Printf("  • %s\n", uri)
		}
	}

	if greet.DCP != nil {
		fmt.Println("Data Collection Policy: present (see raw XML for details).")
	}
}
