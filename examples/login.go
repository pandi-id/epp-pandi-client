package examples

import (
	"context"
	"fmt"
	"log"
)

// ExampleLogin demonstrates a full connect → login → logout cycle.
// RFC 5730 Section 2.9.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1
func ExampleLogin() {
	client, err := connect()
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer client.Close()

	fmt.Println("Login successful")

	resp, err := client.Logout(context.Background())
	if err != nil {
		log.Fatalf("logout: %v", err)
	}
	fmt.Printf("Logout response:\n%s\n", resp)
}
