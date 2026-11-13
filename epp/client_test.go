package epp

import (
	"context"
	"crypto/tls"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestNewClient(t *testing.T) {
	t.Run("default_values", func(t *testing.T) {
		client, err := NewClient()
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}
		if client.MaxRetries != 3 {
			t.Errorf("expected MaxRetries=3, got %d", client.MaxRetries)
		}
		if client.RetryDelay != 1*time.Second {
			t.Errorf("expected RetryDelay=1s, got %v", client.RetryDelay)
		}
	})

	t.Run("with_retry", func(t *testing.T) {
		client, err := NewClient(WithRetry(5, 2*time.Second))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}
		if client.MaxRetries != 5 {
			t.Errorf("expected MaxRetries=5, got %d", client.MaxRetries)
		}
		if client.RetryDelay != 2*time.Second {
			t.Errorf("expected RetryDelay=2s, got %v", client.RetryDelay)
		}
	})

	t.Run("with_rate_limit", func(t *testing.T) {
		client, err := NewClient(WithRateLimit(10.0, 1))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}
		if client.RateLimiter == nil {
			t.Error("expected RateLimiter to be set")
		}
	})

	t.Run("with_transaction_id", func(t *testing.T) {
		client, err := NewClient(WithTransactionID("TEST"))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}
		if client.TxnIDGenerator == nil {
			t.Error("expected TxnIDGenerator to be set")
		}
		if client.TxnIDGenerator.prefix != "TEST" {
			t.Errorf("expected prefix=TEST, got %s", client.TxnIDGenerator.prefix)
		}
	})

	t.Run("with_insecure_skip_verify", func(t *testing.T) {
		client, err := NewClient(WithInsecureSkipVerify(true))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}
		if !client.InsecureSkipVerify {
			t.Error("expected InsecureSkipVerify=true")
		}
	})

	t.Run("with_tls_config", func(t *testing.T) {
		tlsConfig := &tls.Config{MinVersion: tls.VersionTLS13}
		client, err := NewClient(WithTLSConfig(tlsConfig))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}
		if client.TLSConfig == nil {
			t.Error("expected TLSConfig to be set")
		}
		if client.TLSConfig.MinVersion != tls.VersionTLS13 {
			t.Errorf("expected MinVersion=TLS1.3, got %d", client.TLSConfig.MinVersion)
		}
	})
}

func TestTransactionIDGenerator(t *testing.T) {
	t.Run("generate_unique_ids", func(t *testing.T) {
		gen := NewTransactionIDGenerator("TEST")
		ids := make(map[string]bool)

		for i := 0; i < 1000; i++ {
			id := gen.Generate()
			if ids[id] {
				t.Errorf("duplicate transaction ID generated: %s", id)
			}
			ids[id] = true
		}
	})

	t.Run("format", func(t *testing.T) {
		gen := NewTransactionIDGenerator("PREFIX")
		id := gen.Generate()

		if len(id) < 20 {
			t.Errorf("transaction ID too short: %s", id)
		}
	})
}

func TestCalculateBackoff(t *testing.T) {
	tests := []struct {
		attempt  int
		base     time.Duration
		expected time.Duration
	}{
		{0, 1 * time.Second, 1 * time.Second},
		{1, 1 * time.Second, 2 * time.Second},
		{2, 1 * time.Second, 4 * time.Second},
		{3, 1 * time.Second, 8 * time.Second},
		{10, 1 * time.Second, 30 * time.Second},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := calculateBackoff(tt.attempt, tt.base)
			if result != tt.expected {
				t.Errorf("calculateBackoff(%d, %v) = %v, want %v",
					tt.attempt, tt.base, result, tt.expected)
			}
		})
	}
}

func TestRedactCredentials(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "password",
			input:    "<pw>secret123</pw>",
			expected: "<pw>***REDACTED***</pw>",
		},
		{
			name:     "new_password",
			input:    "<newPW>newsecret456</newPW>",
			expected: "<newPW>***REDACTED***</newPW>",
		},
		{
			name:     "both",
			input:    "<pw>old</pw><newPW>new</newPW>",
			expected: "<pw>***REDACTED***</pw><newPW>***REDACTED***</newPW>",
		},
		{
			name:     "no_credentials",
			input:    "<domain>example.com</domain>",
			expected: "<domain>example.com</domain>",
		},
		{
			name:     "domain_authinfo_with_roid",
			input:    `<domain:authInfo><domain:pw roid="SH8013-REP">2fooBAR</domain:pw></domain:authInfo>`,
			expected: `<domain:authInfo><domain:pw roid="SH8013-REP">***REDACTED***</domain:pw></domain:authInfo>`,
		},
		{
			name:     "contact_authinfo",
			input:    "<contact:authInfo><contact:pw>2fooBAR</contact:pw></contact:authInfo>",
			expected: "<contact:authInfo><contact:pw>***REDACTED***</contact:pw></contact:authInfo>",
		},
		{
			name:     "login_and_authinfo_in_one_frame",
			input:    "<pw>old</pw><domain:pw>auth1</domain:pw><contact:pw>auth2</contact:pw>",
			expected: "<pw>***REDACTED***</pw><domain:pw>***REDACTED***</domain:pw><contact:pw>***REDACTED***</contact:pw>",
		},
		{
			name:     "empty_authinfo_untouched",
			input:    "<domain:authInfo><domain:pw/></domain:authInfo>",
			expected: "<domain:authInfo><domain:pw/></domain:authInfo>",
		},
		{
			name:     "similar_names_untouched",
			input:    "<domain:pwx>keep</domain:pwx><newpw>keep</newpw>",
			expected: "<domain:pwx>keep</domain:pwx><newpw>keep</newpw>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := redactCredentials(tt.input)
			if result != tt.expected {
				t.Errorf("redactCredentials() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestRateLimiter(t *testing.T) {
	t.Run("enforces_rate_limit", func(t *testing.T) {
		limiter := rate.NewLimiter(rate.Limit(2.0), 1)
		ctx := context.Background()

		start := time.Now()
		for i := 0; i < 3; i++ {
			if err := limiter.Wait(ctx); err != nil {
				t.Fatalf("Wait() failed: %v", err)
			}
		}
		elapsed := time.Since(start)

		if elapsed < 500*time.Millisecond {
			t.Errorf("rate limiter did not enforce limit, elapsed: %v", elapsed)
		}
	})
}

func TestIsRetryableError(t *testing.T) {
	t.Run("nil_error", func(t *testing.T) {
		if isRetryableError(nil) {
			t.Error("nil error should not be retryable")
		}
	})
}

func TestGetTLSVersionString(t *testing.T) {
	tests := []struct {
		version  uint16
		expected string
	}{
		{tls.VersionTLS10, "1.0"},
		{tls.VersionTLS11, "1.1"},
		{tls.VersionTLS12, "1.2"},
		{tls.VersionTLS13, "1.3"},
		{0xFFFF, "unknown (65535)"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := getTLSVersionString(tt.version)
			if result != tt.expected {
				t.Errorf("getTLSVersionString(%d) = %v, want %v",
					tt.version, result, tt.expected)
			}
		})
	}
}
