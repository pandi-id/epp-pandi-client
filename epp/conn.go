package epp

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/al0fayz/epp-pandi-client/frames"
)

// getTLSVersionString converts TLS version number to readable string
func getTLSVersionString(version uint16) string {
	switch version {
	case tls.VersionTLS10:
		return "1.0"
	case tls.VersionTLS11:
		return "1.1"
	case tls.VersionTLS12:
		return "1.2"
	case tls.VersionTLS13:
		return "1.3"
	default:
		return fmt.Sprintf("unknown (%d)", version)
	}
}

type Client struct {
	// this is connection from epp
	Conn               net.Conn
	TLSConfig          *tls.Config
	InsecureSkipVerify bool // Skip server certificate verification (for development/testing)
}

// Close closes the EPP connection
func (c *Client) Close() error {
	if c.Conn != nil {
		return c.Conn.Close()
	}
	return nil
}

// IsConnected checks if the client has an active connection
func (c *Client) IsConnected() bool {
	return c.Conn != nil
}

func (client *Client) Connect(addr string) ([]byte, error) {
	if addr == "" {
		return nil, fmt.Errorf("addr cannot be empty")
	}

	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("addr must be host:port: %w", err)
	}

	if host == "" {
		return nil, fmt.Errorf("host cannot be empty")
	}

	// === Secure TLS configuration ===
	// 1) Load Root CAs (server CA) - don't rely on InsecureSkipVerify
	rootCAs, err := x509.SystemCertPool()
	if err != nil || rootCAs == nil {
		rootCAs = x509.NewCertPool()
	}
	// If registry uses private CA, add to rootCAs:
	caPEM, _ := os.ReadFile("/ssl-certs/pandi.crt")
	rootCAs.AppendCertsFromPEM(caPEM)

	// 2) Ensure client.TLSConfig is properly configured
	if client.TLSConfig == nil {
		client.TLSConfig = &tls.Config{}
	}

	if len(client.TLSConfig.Certificates) == 0 {
		return nil, fmt.Errorf("client TLS certificate not set in TLSConfig.Certificates")
	}

	client.TLSConfig.ServerName = host
	client.TLSConfig.RootCAs = rootCAs
	client.TLSConfig.MinVersion = tls.VersionTLS13

	// Use InsecureSkipVerify flag - common for EPP development environments
	client.TLSConfig.InsecureSkipVerify = client.InsecureSkipVerify

	// NOTE: Certificates (client cert+key) should be set beforehand.
	// Ensure cert file contains leaf + intermediate(s) (do NOT include root).

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	d := tls.Dialer{Config: client.TLSConfig}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		log.Println(err.Error())
		return nil, fmt.Errorf("tls dial failed: %w", err)
	}

	log.Println("TLS connection established")

	// Optional: check TLS status for debugging
	if tlsConn, ok := conn.(*tls.Conn); ok {
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			conn.Close()
			return nil, fmt.Errorf("handshake failed: %w", err)
		}

		log.Println("TLS handshake completed successfully")

		st := tlsConn.ConnectionState()
		log.Printf("TLS Version: %s", getTLSVersionString(st.Version))
		log.Printf("Cipher Suite: %s", tls.CipherSuiteName(st.CipherSuite))
		log.Printf("Server certificates received: %d", len(st.PeerCertificates))
		log.Printf("Client certificates configured: %d", len(client.TLSConfig.Certificates))
		log.Printf("Handshake complete: %t", st.HandshakeComplete)
	}

	// Set read timeout sebelum membaca greeting
	err = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to set read deadline: %w", err)
	}

	log.Println("Reading EPP greeting...")

	// Use channel untuk non-blocking read dengan timeout
	type result struct {
		data []byte
		err  error
	}

	ch := make(chan result, 1)
	go func() {
		greeting, err := ReadEPPMessage(conn)
		ch <- result{data: greeting, err: err}
	}()

	// Wait for result or timeout
	select {
	case res := <-ch:
		if res.err != nil {
			conn.Close()
			return nil, fmt.Errorf("read greeting failed: %w", res.err)
		}
		log.Printf("EPP greeting received: %d bytes", len(res.data))
		client.Conn = conn
		log.Println("Connected to", addr)
		return res.data, nil

	case <-time.After(30 * time.Second):
		conn.Close()
		return nil, fmt.Errorf("timeout reading EPP greeting")
	}
}

func (c *Client) Send(ctx context.Context, data []byte) ([]byte, error) {
	if c.Conn == nil {
		return nil, fmt.Errorf("connection is nil")
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("data cannot be empty")
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- WriteMessage(c.Conn, data)
	}()

	select {
	case <-ctx.Done():
		_ = c.Conn.Close()
		return nil, ctx.Err()
	case err := <-errCh:
		if err != nil {
			_ = c.Conn.Close()
			return nil, fmt.Errorf("write message failed: %w", err)
		}
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = c.Conn.SetReadDeadline(deadline)
	} else {
		_ = c.Conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	}

	type result struct {
		msg []byte
		err error
	}
	resultCh := make(chan result, 1)
	go func() {
		msg, err := ReadEPPMessage(c.Conn)
		resultCh <- result{msg: msg, err: err}
	}()

	select {
	case <-ctx.Done():
		_ = c.Conn.Close()
		return nil, ctx.Err()
	case res := <-resultCh:
		if res.err != nil {
			_ = c.Conn.Close()
			return nil, fmt.Errorf("read message failed: %w", res.err)
		}
		return res.msg, nil
	}
}

// Login will perform a login to an EPP server.
func (c *Client) Login(ctx context.Context, username, password string) ([]byte, error) {
	if username == "" {
		return nil, fmt.Errorf("username cannot be empty")
	}
	if password == "" {
		return nil, fmt.Errorf("password cannot be empty")
	}

	login := frames.Login{
		ClientID: username,
		Password: password,
		Options: frames.LoginOptions{
			Version:  "1.0",
			Language: "en",
		},
		Services: frames.LoginServices{
			ObjectURI: []string{
				"urn:ietf:params:xml:ns:domain-1.0",
				"urn:ietf:params:xml:ns:contact-1.0",
				"urn:ietf:params:xml:ns:host-1.0",
			},
			ServiceExtension: frames.LoginServiceExtension{
				ExtensionURI: []string{
					"urn:ietf:params:xml:ns:secDNS-1.0",
					"urn:ietf:params:xml:ns:secDNS-1.1",
				},
			},
		},
	}

	encoded, err := Encode(login, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encoded)
}

func (c *Client) Logout(ctx context.Context) ([]byte, error) {
	logout := frames.Logout{}
	encoded, err := Encode(logout, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encoded)
}
