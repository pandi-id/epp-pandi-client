package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
)

// ExampleLogin demonstrates the full connect → login → logout cycle using
// WithSession. The greeting is parsed and its service menu printed.
// RFC 5730 Section 2.9.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1
func ExampleLogin() error {
	return WithSession(func(ctx context.Context, client *epp.Client) error {
		g := client.Greeting()
		fmt.Printf("Logged in to %s\n", g.ServerID)
		fmt.Printf("Server objects:    %v\n", g.ServiceMenu.ObjectURIs)
		fmt.Printf("Server extensions: %v\n", g.ServiceMenu.ExtensionURIs)
		return nil
	})
}
