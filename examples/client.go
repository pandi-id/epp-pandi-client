// Package examples demonstrates usage of the EPP client library.
// Each function shows one RFC feature; call them from cmd/epp-client/main.go.
//
// Prerequisites:
//   - Copy .env.example to .env and fill in your EPP server credentials.
//   - Run ssl-generator.sh to create self-signed certs for local testing.
package examples

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
)

// Login creates a connected and authenticated EPP client.
// The caller is responsible for calling client.Logout and client.Close.
func Login() (*epp.Client, error) {
	return connect()
}

// connect is the shared internal helper used by all examples.
func connect() (*epp.Client, error) {
	cert, err := tls.LoadX509KeyPair(CERTPATH, KEYPATH)
	if err != nil {
		return nil, fmt.Errorf("load cert: %w", err)
	}

	client, err := epp.NewClient(
		epp.WithTLSConfig(&tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS13,
		}),
		epp.WithInsecureSkipVerify(INSECURE_SKIP_VERIFY),
		epp.WithTransactionID("EPP"),
		epp.WithDebug(DEBUG),
	)
	if err != nil {
		return nil, fmt.Errorf("new client: %w", err)
	}

	addr := net.JoinHostPort(HOST, PORT)
	if _, err := client.Connect(addr); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("connect %s: %w", addr, err)
	}

	if _, err := client.Login(context.Background(), USERNAME, PASSWORD); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("login: %w", err)
	}

	return client, nil
}
