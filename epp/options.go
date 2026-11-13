package epp

import (
	"crypto/tls"
	"time"

	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

// ClientOption defines a functional option for configuring Client.
type ClientOption func(*Client) error

// WithTLSConfig sets the TLS configuration. Certificates (or
// GetClientCertificate) must be provided for mutual TLS (RFC 5734 Section 9).
// MinVersion is respected when set; otherwise TLS 1.2 is enforced.
func WithTLSConfig(config *tls.Config) ClientOption {
	return func(c *Client) error {
		c.TLSConfig = config
		return nil
	}
}

// WithInsecureSkipVerify disables server certificate verification.
// WARNING: only for development/testing with self-signed registry certificates.
func WithInsecureSkipVerify(skip bool) ClientOption {
	return func(c *Client) error {
		c.InsecureSkipVerify = skip
		return nil
	}
}

// WithRetry configures SendWithRetry.
func WithRetry(maxRetries int, retryDelay time.Duration) ClientOption {
	return func(c *Client) error {
		c.MaxRetries = maxRetries
		c.RetryDelay = retryDelay
		return nil
	}
}

// WithRateLimit limits outgoing commands to requestsPerSecond with the given burst.
func WithRateLimit(requestsPerSecond float64, burst int) ClientOption {
	return func(c *Client) error {
		c.RateLimiter = rate.NewLimiter(rate.Limit(requestsPerSecond), burst)
		return nil
	}
}

// WithTransactionID sets the clTRID prefix. A generator with prefix "EPP" is
// installed by default; use WithoutTransactionID to send commands without clTRID.
// RFC 5730 Section 2.5: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.5
func WithTransactionID(prefix string) ClientOption {
	return func(c *Client) error {
		c.TxnIDGenerator = NewTransactionIDGenerator(prefix)
		return nil
	}
}

// WithoutTransactionID disables automatic clTRID injection. clTRID is OPTIONAL
// per RFC 5730 but most registries, including ICANN-accredited ones, require it.
func WithoutTransactionID() ClientOption {
	return func(c *Client) error {
		c.TxnIDGenerator = nil
		return nil
	}
}

// WithCertificateLoader configures dynamic certificate loading from file paths,
// enabling certificate rotation without restarting the process.
func WithCertificateLoader(certPath, keyPath string) ClientOption {
	return func(c *Client) error {
		loader := NewCertificateLoader(certPath, keyPath)
		if err := loader.Load(); err != nil {
			return err
		}
		if c.TLSConfig == nil {
			c.TLSConfig = &tls.Config{}
		}
		c.TLSConfig.GetClientCertificate = loader.GetClientCertificate
		return nil
	}
}

// WithStaticCertificate loads the client certificate and key from files once.
func WithStaticCertificate(certPath, keyPath string) ClientOption {
	return func(c *Client) error {
		cert, err := tls.LoadX509KeyPair(certPath, keyPath)
		if err != nil {
			return err
		}
		if c.TLSConfig == nil {
			c.TLSConfig = &tls.Config{}
		}
		c.TLSConfig.Certificates = []tls.Certificate{cert}
		return nil
	}
}

// WithDebug installs a development zap logger that prints the greeting and
// every request/response as pretty XML (passwords redacted). false is a no-op.
func WithDebug(debug bool) ClientOption {
	return func(c *Client) error {
		if debug {
			logger, err := zap.NewDevelopment()
			if err != nil {
				return err
			}
			c.Logger = logger
		}
		return nil
	}
}

// WithLogger sets a custom zap logger.
func WithLogger(logger *zap.Logger) ClientOption {
	return func(c *Client) error {
		if logger == nil {
			logger = zap.NewNop()
		}
		c.Logger = logger
		return nil
	}
}

// WithLoginVersion sets the EPP protocol version sent in <login>.
// Defaults to "1.0" per RFC 5730.
func WithLoginVersion(version string) ClientOption {
	return func(c *Client) error {
		c.LoginVersion = version
		return nil
	}
}

// WithLoginLanguage sets the language tag sent in <login> (RFC 5646, e.g. "id").
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
func WithLoginLanguage(lang string) ClientOption {
	return func(c *Client) error {
		c.LoginLanguage = lang
		return nil
	}
}

// WithLoginServices sets the exact <objURI> and <extURI> lists sent in <login>.
// Explicit lists are sent verbatim; pass nil for either to keep the default
// list, which is filtered against the server greeting.
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
func WithLoginServices(objectURIs, extensionURIs []string) ClientOption {
	return func(c *Client) error {
		c.ObjectURIs = objectURIs
		c.ExtensionURIs = extensionURIs
		return nil
	}
}

// WithTimeouts overrides the network deadlines. Zero fields keep their defaults.
func WithTimeouts(t Timeouts) ClientOption {
	return func(c *Client) error {
		if t.Dial > 0 {
			c.Timeouts.Dial = t.Dial
		}
		if t.Greeting > 0 {
			c.Timeouts.Greeting = t.Greeting
		}
		if t.Read > 0 {
			c.Timeouts.Read = t.Read
		}
		if t.Write > 0 {
			c.Timeouts.Write = t.Write
		}
		return nil
	}
}

// NewClient creates a Client with sane defaults: 3 retries, 1s base delay,
// no-op logger, EPP 1.0 / "en" login options, default timeouts, and a clTRID
// generator with prefix "EPP".
func NewClient(opts ...ClientOption) (*Client, error) {
	client := &Client{
		MaxRetries:     3,
		RetryDelay:     1 * time.Second,
		Logger:         zap.NewNop(),
		LoginVersion:   "1.0",
		LoginLanguage:  "en",
		Timeouts:       DefaultTimeouts,
		TxnIDGenerator: NewTransactionIDGenerator("EPP"),
	}

	for _, opt := range opts {
		if err := opt(client); err != nil {
			return nil, err
		}
	}

	return client, nil
}
