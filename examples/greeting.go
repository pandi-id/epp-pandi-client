package examples

import (
	"context"
	"fmt"
	"log"

	"github.com/al0fayz/epp-pandi-client/epp"
)

// Greeting sends an EPP <hello> command and prints the server greeting.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
func Greeting(client *epp.Client) {
	raw, err := client.Hello(context.Background())
	if err != nil {
		log.Fatalf("hello: %v", err)
	}
	fmt.Printf("Server greeting:\n%s\n", raw)
}
