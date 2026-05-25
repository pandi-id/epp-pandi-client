package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// ExampleLogin demonstrates a full connect → login → logout cycle.
// RFC 5730 Section 2.9.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1
func ExampleLogin() {
	client, err := connect()
	if err != nil {
		fmt.Printf("connect error: %v\n", err)
		return
	}
	defer client.Close()

	fmt.Println("Login successful")

	raw, err := client.Logout(context.Background())
	if err != nil {
		fmt.Printf("logout error: %v\n", err)
		return
	}

	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)
}
