package examples

import (
	"context"
	"fmt"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
)

// Greeting sends an EPP <hello> command and prints the server greeting.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
func Greeting(client *epp.Client) error {
	raw, err := client.Hello(context.Background())
	if err != nil {
		return fmt.Errorf("hello: %w", err)
	}
	fmt.Printf("Server greeting:\n%s\n", raw)
	return nil
}
