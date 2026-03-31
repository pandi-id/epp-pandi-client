package epp

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"regexp"
	"time"

	"github.com/al0fayz/epp-pandi-client/frames"
	"golang.org/x/time/rate"
)

var (
	passwordRegex = regexp.MustCompile(`<pw>.*?</pw>`)
	newPwRegex    = regexp.MustCompile(`<newPW>.*?</newPW>`)
)

func redactCredentials(data string) string {
	data = passwordRegex.ReplaceAllString(data, "<pw>***REDACTED***</pw>")
	data = newPwRegex.ReplaceAllString(data, "<newPW>***REDACTED***</newPW>")
	return data
}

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

// Client represents an EPP client connection with TLS configuration, retry logic, and rate limiting.
type Client struct {
	Conn               net.Conn
	TLSConfig          *tls.Config
	InsecureSkipVerify bool
	MaxRetries         int
	RetryDelay         time.Duration
	RateLimiter        *rate.Limiter
	TxnIDGenerator     *TransactionIDGenerator
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Temporary() || netErr.Timeout()
	}
	return false
}

func calculateBackoff(attempt int, baseDelay time.Duration) time.Duration {
	backoff := float64(baseDelay) * math.Pow(2, float64(attempt))
	maxBackoff := float64(30 * time.Second)
	if backoff > maxBackoff {
		backoff = maxBackoff
	}
	return time.Duration(backoff)
}

// Close closes the EPP connection and releases associated resources.
func (c *Client) Close() error {
	if c.Conn != nil {
		return c.Conn.Close()
	}
	return nil
}

// IsConnected returns true if the client has an active network connection.
func (c *Client) IsConnected() bool {
	return c.Conn != nil
}

// Connect establishes a TLS connection to the EPP server and reads the greeting message.
// Returns the greeting message bytes on success.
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
	// rootCAs, err := x509.SystemCertPool()
	// if err != nil || rootCAs == nil {
	// 	rootCAs = x509.NewCertPool()
	// }
	// // If registry uses private CA, add to rootCAs:
	// caPEM, _ := os.ReadFile("/ssl-certs/pandi.crt")
	// rootCAs.AppendCertsFromPEM(caPEM)

	// 2) Ensure client.TLSConfig is properly configured
	if client.TLSConfig == nil {
		client.TLSConfig = &tls.Config{}
	}

	if len(client.TLSConfig.Certificates) == 0 {
		return nil, fmt.Errorf("client TLS certificate not set in TLSConfig.Certificates")
	}

	client.TLSConfig.ServerName = host
	// client.TLSConfig.RootCAs = rootCAs
	client.TLSConfig.MinVersion = tls.VersionTLS12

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

// Send transmits an EPP command and waits for the response.
// Enforces rate limiting if configured. Respects context deadlines and cancellation.
func (c *Client) Send(ctx context.Context, data []byte) ([]byte, error) {
	if c.Conn == nil {
		return nil, fmt.Errorf("connection is nil")
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("data cannot be empty")
	}

	if c.RateLimiter != nil {
		if err := c.RateLimiter.Wait(ctx); err != nil {
			return nil, fmt.Errorf("rate limit wait failed: %w", err)
		}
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

// SendWithRetry attempts to send an EPP command with exponential backoff retry logic.
// Only retries on temporary network errors. Non-retryable errors return immediately.
func (c *Client) SendWithRetry(ctx context.Context, data []byte) ([]byte, error) {
	maxRetries := c.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 3
	}

	baseDelay := c.RetryDelay
	if baseDelay <= 0 {
		baseDelay = 1 * time.Second
	}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			backoff := calculateBackoff(attempt-1, baseDelay)
			log.Printf("Retry attempt %d/%d after %v", attempt, maxRetries, backoff)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		resp, err := c.Send(ctx, data)
		if err == nil {
			return resp, nil
		}

		lastErr = err
		if !isRetryableError(err) {
			return nil, fmt.Errorf("non-retryable error: %w", err)
		}

		if attempt == maxRetries {
			return nil, fmt.Errorf("max retries (%d) exceeded: %w", maxRetries, lastErr)
		}
	}

	return nil, fmt.Errorf("unexpected retry loop exit: %w", lastErr)
}

// Login authenticates to the EPP server with the specified credentials.
// Configures standard EPP object namespaces (domain, contact, host) and secDNS extensions.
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
					"urn:ietf:params:xml:ns:secDNS-1.1",
					"urn:ietf:params:xml:ns:rgp-1.0",
					"urn:ietf:params:xml:ns:launch-1.0",
				},
			},
		},
	}

	txnID := ""
	if c.TxnIDGenerator != nil {
		txnID = c.TxnIDGenerator.Generate()
	}

	encoded, err := EncodeWithTxnID(login, ClientXMLAttributes(), txnID)
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encoded)
}

// Logout terminates the EPP session gracefully by sending a logout command.
func (c *Client) Logout(ctx context.Context) ([]byte, error) {
	logout := frames.Logout{}

	txnID := ""
	if c.TxnIDGenerator != nil {
		txnID = c.TxnIDGenerator.Generate()
	}

	encoded, err := EncodeWithTxnID(logout, ClientXMLAttributes(), txnID)
	if err != nil {
		return nil, err
	}
	return c.Send(ctx, encoded)
}

// Hello sends an EPP hello command to request the server greeting.
// Typically used for keep-alive purposes or to retrieve server capabilities.
func (c *Client) Hello(ctx context.Context) ([]byte, error) {
	helloXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
  <hello/>
</epp>`)
	return c.Send(ctx, helloXML)
}

var _ FullEPPClient = (*Client)(nil)
