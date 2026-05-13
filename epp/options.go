package epp

import (
	"crypto/tls"
	"time"

	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

// ClientOption defines a functional option for configuring Client.
type ClientOption func(*Client) error

// WithTLSConfig sets custom TLS configuration for the client.
func WithTLSConfig(config *tls.Config) ClientOption {
	return func(c *Client) error {
		c.TLSConfig = config
		return nil
	}
}

// WithInsecureSkipVerify enables or disables server certificate verification.
// WARNING: Only use true for development/testing with self-signed certificates.
func WithInsecureSkipVerify(skip bool) ClientOption {
	return func(c *Client) error {
		c.InsecureSkipVerify = skip
		return nil
	}
}

// WithRetry configures retry behavior for failed requests.
func WithRetry(maxRetries int, retryDelay time.Duration) ClientOption {
	return func(c *Client) error {
		c.MaxRetries = maxRetries
		c.RetryDelay = retryDelay
		return nil
	}
}

// WithRateLimit configures rate limiting for EPP requests.
func WithRateLimit(requestsPerSecond float64, burst int) ClientOption {
	return func(c *Client) error {
		c.RateLimiter = rate.NewLimiter(rate.Limit(requestsPerSecond), burst)
		return nil
	}
}

// WithTransactionID enables automatic transaction ID generation for all commands.
func WithTransactionID(prefix string) ClientOption {
	return func(c *Client) error {
		c.TxnIDGenerator = NewTransactionIDGenerator(prefix)
		return nil
	}
}

// WithCertificateLoader configures dynamic certificate loading from file paths.
// This enables certificate hot-reload without connection restart.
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

// WithStaticCertificate loads certificate from files and sets it in TLS config.
// Use this for static certificate configuration without hot-reload capability.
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

// WithDebug enables verbose debug logging when true; defaults to false (silent/no-op logger).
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

// WithLogger sets a custom zap logger, overriding the default no-op or debug logger.
func WithLogger(logger *zap.Logger) ClientOption {
	return func(c *Client) error {
		c.Logger = logger
		return nil
	}
}

// WithLoginVersion sets the EPP protocol version sent in the login command.
// Defaults to "1.0" per RFC 5730. Only change when a registry requires a specific version.
func WithLoginVersion(version string) ClientOption {
	return func(c *Client) error {
		c.LoginVersion = version
		return nil
	}
}

// WithLoginLanguage sets the language tag sent in the login command.
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
// Defaults to "en". Use an RFC 5646 language tag (e.g. "id" for Indonesian).
func WithLoginLanguage(lang string) ClientOption {
	return func(c *Client) error {
		c.LoginLanguage = lang
		return nil
	}
}

// NewClient creates a new EPP client with the specified options.
func NewClient(opts ...ClientOption) (*Client, error) {
	client := &Client{
		MaxRetries:    3,
		RetryDelay:    1 * time.Second,
		Logger:        zap.NewNop(),
		LoginVersion:  "1.0",
		LoginLanguage: "en",
	}

	for _, opt := range opts {
		if err := opt(client); err != nil {
			return nil, err
		}
	}

	return client, nil
}
