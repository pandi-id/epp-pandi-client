package examples

import (
	"context"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
)

// Greeting sends an EPP <hello> command and prints the server greeting.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
//
// Note: the greeting is a server-initiated <greeting> element, not a <response>,
// so it is returned as raw XML rather than parsed through frames.Response.
func Greeting(client *epp.Client) {
	raw, err := client.Hello(context.Background())
	if err != nil {
		fmt.Printf("Greeting error: %v\n", err)
		return
	}
	fmt.Printf("Server greeting:\n%s\n", raw)
}
