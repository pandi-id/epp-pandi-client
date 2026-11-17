package epp

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

var (
	// passwordRegex matches the login <pw> and every authInfo password,
	// prefixed or not and with or without attributes (<domain:pw roid="…">,
	// <contact:pw>), so neither the session password nor a transfer
	// authorization code reaches the debug log.
	passwordRegex = regexp.MustCompile(`(?s)<((?:[A-Za-z_][\w.-]*:)?pw)(\s[^>]*)?>.*?</(?:[A-Za-z_][\w.-]*:)?pw>`)
	newPwRegex    = regexp.MustCompile(`<newPW>.*?</newPW>`)
)

// ErrNotConnected is returned by Send when the client has no open connection.
var ErrNotConnected = errors.New("epp: not connected")

func redactCredentials(data string) string {
	data = passwordRegex.ReplaceAllString(data, "<$1$2>***REDACTED***</$1>")
	data = newPwRegex.ReplaceAllString(data, "<newPW>***REDACTED***</newPW>")
	return data
}

func prettyXML(raw string) string {
	var buf bytes.Buffer
	indent := 0
	i := 0
	s := strings.TrimSpace(raw)
	n := len(s)

	for i < n {
		if s[i] != '<' {
			j := strings.IndexByte(s[i:], '<')
			if j < 0 {
				j = n - i
			}
			text := strings.TrimSpace(s[i : i+j])
			if text != "" {
				buf.WriteString(text)
			}
			i += j
			continue
		}

		j := strings.IndexByte(s[i:], '>')
		if j < 0 {
			buf.WriteString(s[i:])
			break
		}
		tag := s[i : i+j+1]
		i += j + 1

		switch {
		case strings.HasPrefix(tag, "<?"):
			buf.WriteString(tag)
			buf.WriteByte('\n')
		case strings.HasPrefix(tag, "<!--"):
			buf.WriteString(strings.Repeat("  ", indent))
			buf.WriteString(tag)
			buf.WriteByte('\n')
		case strings.HasPrefix(tag, "</"):
			indent--
			b := buf.Bytes()
			if len(b) > 0 && b[len(b)-1] != '\n' {
				buf.WriteString(tag)
				buf.WriteByte('\n')
			} else {
				buf.WriteString(strings.Repeat("  ", indent))
				buf.WriteString(tag)
				buf.WriteByte('\n')
			}
		case strings.HasSuffix(tag, "/>"):
			buf.WriteString(strings.Repeat("  ", indent))
			buf.WriteString(tag)
			buf.WriteByte('\n')
		default:
			buf.WriteString(strings.Repeat("  ", indent))
			buf.WriteString(tag)
			indent++
			rest := strings.TrimLeft(s[i:], " \t\r\n")
			if len(rest) == 0 || rest[0] == '<' {
				buf.WriteByte('\n')
			}
		}
	}

	return buf.String()
}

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

// Timeouts groups the network deadlines used by a Client.
// Zero values fall back to the defaults set in NewClient.
type Timeouts struct {
	Dial     time.Duration // TLS dial + handshake
	Greeting time.Duration // waiting for the server <greeting> after connect
	Read     time.Duration // waiting for a command response (when ctx has no deadline)
	Write    time.Duration // writing one command frame
}

// DefaultTimeouts are applied by NewClient.
var DefaultTimeouts = Timeouts{
	Dial:     10 * time.Second,
	Greeting: 30 * time.Second,
	Read:     30 * time.Second,
	Write:    10 * time.Second,
}

// DefaultObjectURIs are the object mappings requested at login when
// WithLoginServices is not used (RFC 5731, 5733, 5732).
var DefaultObjectURIs = []string{
	frames.NameSpaceDomain,
	frames.NameSpaceContact,
	frames.NameSpaceHost,
}

// DefaultExtensionURIs are the extensions requested at login when
// WithLoginServices is not used (RFC 5910, RFC 3915, RFC 8334).
var DefaultExtensionURIs = []string{
	frames.NameSpaceDNSSEC11,
	frames.NameSpaceRGP10,
	frames.NameSpaceLaunch10,
	frames.NameSpaceFee10,
	frames.NameSpaceIDN10,
	frames.NameSpaceIDNLang10,
}

// resultCodeRegex extracts the first <result code="NNNN"> of a response.
var resultCodeRegex = regexp.MustCompile(`<result[^>]*\scode="(\d{4})"`)

// resultCode returns the first result code in raw, or 0 if none is found.
func resultCode(raw []byte) int {
	m := resultCodeRegex.FindSubmatch(raw)
	if m == nil {
		return 0
	}
	n := 0
	for _, b := range m[1] {
		n = n*10 + int(b-'0')
	}
	return n
}

// Client represents one EPP session: a TLS connection plus the login state on it.
// RFC 5734 Section 2: https://www.rfc-editor.org/rfc/rfc5734.html#section-2
//
// A Client serializes Send calls with a mutex because EPP allows only one
// command in flight per session (RFC 5734 Section 4). For parallel commands
// use several Clients, e.g. via SessionPool.
type Client struct {
	Conn               net.Conn
	TLSConfig          *tls.Config
	InsecureSkipVerify bool
	MaxRetries         int
	RetryDelay         time.Duration
	RateLimiter        *rate.Limiter
	TxnIDGenerator     *TransactionIDGenerator
	Logger             *zap.Logger
	LoginVersion       string
	LoginLanguage      string
	Timeouts           Timeouts

	// ObjectURIs / ExtensionURIs override the services requested at login.
	// When nil, the defaults are used and filtered against the server greeting.
	ObjectURIs    []string
	ExtensionURIs []string

	mu       sync.Mutex // serializes Send and guards Conn/greeting
	greeting *frames.Greeting
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	// Connection reset or closed by the peer while sending is worth one retry.
	return errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE)
}

// calculateBackoff returns baseDelay * 2^attempt, capped at 30s.
func calculateBackoff(attempt int, baseDelay time.Duration) time.Duration {
	backoff := float64(baseDelay) * math.Pow(2, float64(attempt))
	maxBackoff := float64(30 * time.Second)
	if backoff > maxBackoff {
		backoff = maxBackoff
	}
	return time.Duration(backoff)
}

// jitter adds up to ±25% randomness so many clients reconnecting at once do
// not retry in lockstep.
func jitter(d time.Duration) time.Duration {
	if d <= 0 {
		return d
	}
	delta := float64(d) * 0.25
	return d + time.Duration((rand.Float64()*2-1)*delta)
}

// Close closes the EPP connection and releases associated resources.
// It does not send <logout>; call Logout first for a clean session end
// (RFC 5730 Section 2.9.1.2).
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closeLocked()
}

func (c *Client) closeLocked() error {
	if c.Conn == nil {
		return nil
	}
	err := c.Conn.Close()
	c.Conn = nil
	c.greeting = nil
	return err
}

// IsConnected returns true while the client holds an open network connection.
func (c *Client) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Conn != nil
}

// Greeting returns the parsed <greeting> received at connect time (or from the
// last Hello), or nil when not connected.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
func (c *Client) Greeting() *frames.Greeting {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.greeting
}

func (c *Client) timeouts() Timeouts {
	t := c.Timeouts
	if t.Dial <= 0 {
		t.Dial = DefaultTimeouts.Dial
	}
	if t.Greeting <= 0 {
		t.Greeting = DefaultTimeouts.Greeting
	}
	if t.Read <= 0 {
		t.Read = DefaultTimeouts.Read
	}
	if t.Write <= 0 {
		t.Write = DefaultTimeouts.Write
	}
	return t
}

// Connect establishes a TLS connection to the EPP server and reads the greeting.
// It is ConnectContext with a background context.
// RFC 5734 Section 2: https://www.rfc-editor.org/rfc/rfc5734.html#section-2
func (c *Client) Connect(addr string) ([]byte, error) {
	return c.ConnectContext(context.Background(), addr)
}

// ConnectContext establishes a TLS connection to the EPP server, reads and
// parses the server <greeting>, and returns the raw greeting bytes.
// RFC 5734 Section 2: https://www.rfc-editor.org/rfc/rfc5734.html#section-2
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
//
// Requirements:
//   - TLSConfig.Certificates must hold the client certificate (mutual TLS,
//     RFC 5734 Section 9). Use WithStaticCertificate or WithTLSConfig.
//   - TLS 1.2 is the minimum version unless TLSConfig.MinVersion is set higher.
func (c *Client) ConnectContext(ctx context.Context, addr string) ([]byte, error) {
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

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.Conn != nil {
		return nil, fmt.Errorf("already connected; call Close first")
	}

	if c.TLSConfig == nil {
		c.TLSConfig = &tls.Config{}
	}
	if len(c.TLSConfig.Certificates) == 0 && c.TLSConfig.GetClientCertificate == nil {
		return nil, fmt.Errorf("client TLS certificate not set (use WithStaticCertificate, WithCertificateLoader or WithTLSConfig)")
	}

	tlsCfg := c.TLSConfig.Clone()
	if tlsCfg.ServerName == "" {
		tlsCfg.ServerName = host
	}
	if tlsCfg.MinVersion == 0 {
		// RFC 5734 Section 9 / ICANN registry requirements: TLS 1.2 or newer.
		tlsCfg.MinVersion = tls.VersionTLS12
	}
	tlsCfg.InsecureSkipVerify = c.InsecureSkipVerify
	if c.InsecureSkipVerify {
		c.Logger.Warn("TLS certificate verification is DISABLED — do not use in production",
			zap.String("addr", addr))
	}

	to := c.timeouts()
	dialCtx, cancel := context.WithTimeout(ctx, to.Dial)
	defer cancel()

	d := tls.Dialer{Config: tlsCfg}
	conn, err := d.DialContext(dialCtx, "tcp", addr)
	if err != nil {
		c.Logger.Error("TLS dial failed", zap.String("addr", addr), zap.Error(err))
		return nil, fmt.Errorf("tls dial failed: %w", err)
	}

	if tlsConn, ok := conn.(*tls.Conn); ok {
		st := tlsConn.ConnectionState()
		c.Logger.Debug("TLS handshake completed",
			zap.String("version", getTLSVersionString(st.Version)),
			zap.String("cipherSuite", tls.CipherSuiteName(st.CipherSuite)),
			zap.Int("serverCerts", len(st.PeerCertificates)),
			zap.Bool("handshakeComplete", st.HandshakeComplete),
		)
	}

	greeting, err := c.readWithDeadline(ctx, conn, to.Greeting)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("read greeting failed: %w", err)
	}
	c.Logger.Sugar().Debugf("EPP greeting:\n%s", prettyXML(string(greeting)))

	parsed, err := frames.ParseGreeting(greeting)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("parse greeting failed: %w", err)
	}

	c.Conn = conn
	c.greeting = parsed
	c.Logger.Info("Connected to EPP server",
		zap.String("addr", addr),
		zap.String("svID", parsed.ServerID),
		zap.Strings("objURI", parsed.ServiceMenu.ObjectURIs),
		zap.Strings("extURI", parsed.ServiceMenu.ExtensionURIs),
	)
	return greeting, nil
}

// readWithDeadline reads one EPP frame, honouring both ctx and a fallback timeout.
func (c *Client) readWithDeadline(ctx context.Context, conn net.Conn, fallback time.Duration) ([]byte, error) {
	deadline := time.Now().Add(fallback)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetReadDeadline(deadline)

	type result struct {
		msg []byte
		err error
	}
	ch := make(chan result, 1)
	go func() {
		msg, err := c.readEPPMessage(conn)
		ch <- result{msg, err}
	}()

	select {
	case <-ctx.Done():
		_ = conn.Close() // unblock the reader
		return nil, ctx.Err()
	case res := <-ch:
		return res.msg, res.err
	}
}

// Send transmits one EPP frame and waits for the response.
// RFC 5734 Section 4: https://www.rfc-editor.org/rfc/rfc5734.html#section-4
//
// Calls are serialized per Client. Rate limiting (if configured) is applied
// before the frame is written. On any transport error, or when ctx is
// cancelled, the connection is closed and the client must reconnect.
func (c *Client) Send(ctx context.Context, data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("data cannot be empty")
	}
	if c.RateLimiter != nil {
		if err := c.RateLimiter.Wait(ctx); err != nil {
			return nil, fmt.Errorf("rate limit wait failed: %w", err)
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.Conn == nil {
		return nil, ErrNotConnected
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	to := c.timeouts()
	// Format the frames only when Debug is on; the default logger is a no-op.
	debug := c.Logger.Core().Enabled(zap.DebugLevel)
	if debug {
		c.Logger.Sugar().Debugf("EPP request:\n%s", prettyXML(redactCredentials(string(data))))
	}

	if err := writeMessage(c.Conn, data, to.Write); err != nil {
		_ = c.closeLocked()
		return nil, fmt.Errorf("write message failed: %w", err)
	}

	msg, err := c.readWithDeadline(ctx, c.Conn, to.Read)
	if err != nil {
		_ = c.closeLocked()
		return nil, fmt.Errorf("read message failed: %w", err)
	}
	if debug {
		// <domain:infData> returns authInfo to the sponsoring registrar.
		c.Logger.Sugar().Debugf("EPP response:\n%s", prettyXML(redactCredentials(string(msg))))
	}

	// RFC 5730 Section 3: results 1500, 2500, 2501 and 2502 mean the server is
	// closing the connection. Drop ours too so IsConnected reflects reality and
	// SessionPool discards the session on Release.
	if code := resultCode(msg); frames.CodeClosesSession(code) {
		c.Logger.Info("Server is ending the session", zap.Int("code", code))
		_ = c.closeLocked()
	}
	return msg, nil
}

// SendWithRetry sends with exponential backoff (plus jitter) on temporary
// network errors. Non-retryable errors are returned immediately. Because Send
// closes the connection on failure, a retry only succeeds if the caller's
// connection is still open; for session-level recovery use SessionPool.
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
			backoff := jitter(calculateBackoff(attempt-1, baseDelay))
			c.Logger.Info("Retrying EPP command",
				zap.Int("attempt", attempt),
				zap.Int("maxRetries", maxRetries),
				zap.Duration("backoff", backoff),
			)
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
	}
	return nil, fmt.Errorf("max retries (%d) exceeded: %w", maxRetries, lastErr)
}

// loginServices returns the objURI/extURI lists to request. Explicit lists are
// sent verbatim; the defaults are filtered against the server greeting so the
// client never requests a service the server did not advertise.
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
func (c *Client) loginServices() (objURIs, extURIs []string) {
	objURIs, extURIs = c.ObjectURIs, c.ExtensionURIs
	explicitObj, explicitExt := objURIs != nil, extURIs != nil
	if !explicitObj {
		objURIs = DefaultObjectURIs
	}
	if !explicitExt {
		extURIs = DefaultExtensionURIs
	}
	g := c.greeting
	if g == nil {
		return objURIs, extURIs
	}
	if !explicitObj && len(g.ServiceMenu.ObjectURIs) > 0 {
		objURIs = intersect(objURIs, g.ServiceMenu.ObjectURIs, c.Logger, "objURI")
	}
	if !explicitExt && len(g.ServiceMenu.ExtensionURIs) > 0 {
		extURIs = intersect(extURIs, g.ServiceMenu.ExtensionURIs, c.Logger, "extURI")
	}
	return objURIs, extURIs
}

func intersect(want, offered []string, logger *zap.Logger, kind string) []string {
	var out []string
	for _, w := range want {
		found := false
		for _, o := range offered {
			if o == w {
				found = true
				break
			}
		}
		if found {
			out = append(out, w)
		} else {
			logger.Debug("Server does not advertise service; omitting from login",
				zap.String("kind", kind), zap.String("uri", w))
		}
	}
	return out
}

// Login authenticates the session.
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
//
// The <svcs> block is derived from DefaultObjectURIs/DefaultExtensionURIs
// filtered by the server greeting, or from WithLoginServices when set.
func (c *Client) Login(ctx context.Context, username, password string) ([]byte, error) {
	return c.login(ctx, username, password, "")
}

// LoginWithNewPassword authenticates and changes the password in the same
// command (<newPW>).
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
func (c *Client) LoginWithNewPassword(ctx context.Context, username, password, newPassword string) ([]byte, error) {
	if newPassword == "" {
		return nil, fmt.Errorf("new password cannot be empty")
	}
	return c.login(ctx, username, password, newPassword)
}

func (c *Client) login(ctx context.Context, username, password, newPassword string) ([]byte, error) {
	if username == "" {
		return nil, fmt.Errorf("username cannot be empty")
	}
	if password == "" {
		return nil, fmt.Errorf("password cannot be empty")
	}

	version := c.LoginVersion
	if version == "" {
		version = "1.0"
	}
	language := c.LoginLanguage
	if language == "" {
		language = "en"
	}

	c.mu.Lock()
	objURIs, extURIs := c.loginServices()
	c.mu.Unlock()

	login := frames.NewLogin(username, password, objURIs, extURIs)
	login.NewPassword = newPassword
	login.Options = frames.LoginOptions{Version: version, Language: language}
	return c.sendCommand(ctx, login, "login")
}

// Logout ends the session. The server closes the connection after replying
// with result 1500, so the caller should Close afterwards.
// RFC 5730 Section 2.9.1.2: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.2
func (c *Client) Logout(ctx context.Context) ([]byte, error) {
	return c.sendCommand(ctx, frames.Logout{}, "logout")
}

// Hello asks the server to resend its greeting and refreshes Greeting().
// RFC 5730 Section 2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.3
func (c *Client) Hello(ctx context.Context) ([]byte, error) {
	encoded, err := Encode(frames.Hello{}, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	raw, err := c.Send(ctx, encoded)
	if err != nil {
		return nil, err
	}
	if g, perr := frames.ParseGreeting(raw); perr == nil && g.ServerID != "" {
		c.mu.Lock()
		c.greeting = g
		c.mu.Unlock()
	}
	return raw, nil
}

var _ FullEPPClient = (*Client)(nil)
