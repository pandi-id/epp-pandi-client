package examples

import (
	"context"
	"fmt"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
)

// WithSession runs fn inside one complete EPP session:
//
//	connect (greeting) → login → fn → logout → close
//
// RFC 5730 Section 2.9.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1
//
// This is the pattern every single-command example should follow. The session
// is always logged out and closed, even when fn returns an error. Set
// EPP_DEBUG=true in .env to see the greeting, every request and every response
// as pretty-printed XML (passwords are redacted).
func WithSession(fn func(ctx context.Context, client *epp.Client) error) error {
	client, err := connect() // Connect + Login
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	runErr := fn(ctx, client)

	// Logout on a fresh context so a cancelled command context does not
	// prevent a clean session end. RFC 5730 Section 2.9.1.2.
	logoutCtx, cancelLogout := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelLogout()
	if _, err := client.Logout(logoutCtx); err != nil && runErr == nil {
		return fmt.Errorf("logout: %w", err)
	}

	return runErr
}
