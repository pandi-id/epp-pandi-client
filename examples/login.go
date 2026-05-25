package examples

import (
	"context"
	"fmt"
)

// ExampleLogin runs the full connect → greeting → login → logout cycle.
//
// RFC 5730 Section 2.4:   https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4   (greeting)
// RFC 5730 Section 2.9.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1 (login/logout)
//
// Session lifecycle
//
//   1. TCP + TLS connect (mutual TLS, client cert required for PANDI)
//   2. Server sends a <greeting> automatically — no command required
//   3. Client sends <login> with username, password, supported version,
//      language, and the list of services + extensions it intends to use
//   4. Server responds with 1000 on success or 2200 (auth error) /
//      2502 (session limit) on failure
//   5. Client issues normal commands…
//   6. Client sends <logout>; server responds with 1500
//      ("Command completed successfully; ending session") and closes the
//      TCP connection
//
// The connect() helper used here is defined in client.go and handles TLS,
// cert loading, transaction-ID generation, and the initial Login call.
func ExampleLogin() {
	// ─── Connect + login ─────────────────────────────────────────────────
	client, err := connect()
	if err != nil {
		fmt.Printf("Login error: %v\n", err)
		return
	}
	defer client.Close()
	fmt.Println("Connected, greeted, and authenticated successfully.")

	// ─── Logout ──────────────────────────────────────────────────────────
	raw, err := client.Logout(context.Background())
	if err != nil {
		fmt.Printf("Logout transport error: %v\n", err)
		return
	}

	printSection("Response XML (logout)")
	printResponse(raw)

	// Logout returns 1500 ("ending session"); parseResponse treats it as
	// success because the code is in the 1xxx range.
	resp, err := parseResponse(raw, nil, nil)
	if err != nil {
		fmt.Printf("Logout error: %v\n", err)
		return
	}

	printSection("Parsed Result")
	printResult(resp)
	fmt.Println("Session ended.")
}
