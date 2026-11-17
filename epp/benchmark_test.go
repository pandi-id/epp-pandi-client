package epp

import (
	"context"
	"crypto/tls"
	"testing"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
	"golang.org/x/time/rate"
)

// BenchmarkNewClient benchmarks client initialization with various options
func BenchmarkNewClient(b *testing.B) {
	b.Run("default", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := NewClient()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("with_retry", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := NewClient(WithRetry(5, 2*time.Second))
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("with_rate_limit", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := NewClient(WithRateLimit(10.0, 1))
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("with_transaction_id", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := NewClient(WithTransactionID("BENCH"))
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("with_tls_config", func(b *testing.B) {
		tlsConfig := &tls.Config{
			MinVersion: tls.VersionTLS13,
		}
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := NewClient(WithTLSConfig(tlsConfig))
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("with_all_options", func(b *testing.B) {
		tlsConfig := &tls.Config{
			MinVersion: tls.VersionTLS13,
		}
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := NewClient(
				WithRetry(5, 2*time.Second),
				WithRateLimit(10.0, 1),
				WithTransactionID("BENCH"),
				WithTLSConfig(tlsConfig),
			)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkTransactionIDGenerate benchmarks transaction ID generation speed
func BenchmarkTransactionIDGenerate(b *testing.B) {
	gen := NewTransactionIDGenerator("BENCH")

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = gen.Generate()
	}
}

// BenchmarkTransactionIDGenerateConcurrent benchmarks concurrent transaction ID generation
func BenchmarkTransactionIDGenerateConcurrent(b *testing.B) {
	gen := NewTransactionIDGenerator("BENCH")

	b.ResetTimer()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = gen.Generate()
		}
	})
}

// BenchmarkDomainCreateBuilder benchmarks builder pattern construction
func BenchmarkDomainCreateBuilder(b *testing.B) {
	b.Run("minimal", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = NewDomainCreateBuilder("example.id").Build()
		}
	})

	b.Run("with_period", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = NewDomainCreateBuilder("example.id").
				WithPeriod(2, "y").
				Build()
		}
	})

	b.Run("with_nameservers", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = NewDomainCreateBuilder("example.id").
				WithNameservers("ns1.example.id", "ns2.example.id").
				Build()
		}
	})

	b.Run("full_build", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = NewDomainCreateBuilder("example.id").
				WithPeriod(2, "y").
				WithNameservers("ns1.example.id", "ns2.example.id").
				WithRegistrant("CONTACT-123").
				WithContact("admin", "CONTACT-456").
				WithContact("tech", "CONTACT-789").
				WithAuthInfo("secret123").
				Build()
		}
	})
}

// BenchmarkRateLimiter benchmarks rate limiter overhead
func BenchmarkRateLimiter(b *testing.B) {
	b.Run("no_rate_limit", func(b *testing.B) {
		client, _ := NewClient()
		ctx := context.Background()

		b.ResetTimer()
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			if client.RateLimiter != nil {
				_ = client.RateLimiter.Wait(ctx)
			}
		}
	})

	b.Run("with_rate_limit_10rps", func(b *testing.B) {
		limiter := rate.NewLimiter(10.0, 1)
		ctx := context.Background()

		b.ResetTimer()
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			_ = limiter.Wait(ctx)
		}
	})

	b.Run("with_rate_limit_100rps", func(b *testing.B) {
		limiter := rate.NewLimiter(100.0, 10)
		ctx := context.Background()

		b.ResetTimer()
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			_ = limiter.Wait(ctx)
		}
	})
}

// BenchmarkEncodeWithTxnID benchmarks XML encoding with transaction ID injection
func BenchmarkEncodeWithTxnID(b *testing.B) {
	domainCheck := frames.DomainCheckType{
		Check: frames.DomainCheck{
			Names: []string{"example.id"},
		},
	}

	b.Run("without_txnid", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := EncodeWithTxnID(domainCheck, ClientXMLAttributes(), "")
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("with_txnid", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := EncodeWithTxnID(domainCheck, ClientXMLAttributes(), "BENCH-12345")
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("domain_create", func(b *testing.B) {
		domainCreate := NewDomainCreateBuilder("example.id").
			WithPeriod(1, "y").
			WithNameservers("ns1.example.id", "ns2.example.id").
			WithRegistrant("CONTACT-123").
			WithAuthInfo("secret").
			Build()

		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := EncodeWithTxnID(domainCreate, ClientXMLAttributes(), "BENCH-12345")
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkRedactCredentials benchmarks credential redaction performance
func BenchmarkRedactCredentials(b *testing.B) {
	b.Run("no_credentials", func(b *testing.B) {
		data := `<?xml version="1.0"?><epp><command><check><domain:check><domain:name>example.id</domain:name></domain:check></check></command></epp>`
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = redactCredentials(data)
		}
	})

	b.Run("with_password", func(b *testing.B) {
		data := `<?xml version="1.0"?><epp><command><login><clID>user</clID><pw>secret123</pw></login></command></epp>`
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = redactCredentials(data)
		}
	})

	b.Run("with_newpw", func(b *testing.B) {
		data := `<?xml version="1.0"?><epp><command><login><clID>user</clID><pw>old</pw><newPW>newsecret</newPW></login></command></epp>`
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = redactCredentials(data)
		}
	})

	b.Run("multiple_passwords", func(b *testing.B) {
		data := `<?xml version="1.0"?><epp><command><create><domain:create><domain:name>example.id</domain:name><domain:authInfo><domain:pw>secret1</domain:pw></domain:authInfo></domain:create></create><login><pw>secret2</pw></login></command></epp>`
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = redactCredentials(data)
		}
	})
}

// BenchmarkCalculateBackoff benchmarks exponential backoff calculation
func BenchmarkCalculateBackoff(b *testing.B) {
	baseDelay := 1 * time.Second

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = calculateBackoff(i%10, baseDelay)
	}
}

// BenchmarkIsRetryableError benchmarks error classification
func BenchmarkIsRetryableError(b *testing.B) {
	b.Run("nil_error", func(b *testing.B) {
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = isRetryableError(nil)
		}
	})

	b.Run("timeout_error", func(b *testing.B) {
		err := &mockTimeoutError{timeout: true}
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = isRetryableError(err)
		}
	})

	b.Run("temporary_error", func(b *testing.B) {
		err := &mockTimeoutError{temporary: true}
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = isRetryableError(err)
		}
	})
}

// BenchmarkGetTLSVersionString benchmarks TLS version string conversion
func BenchmarkGetTLSVersionString(b *testing.B) {
	versions := []uint16{
		tls.VersionTLS10,
		tls.VersionTLS11,
		tls.VersionTLS12,
		tls.VersionTLS13,
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = getTLSVersionString(versions[i%len(versions)])
	}
}

// mockTimeoutError implements net.Error for benchmarking
type mockTimeoutError struct {
	timeout   bool
	temporary bool
}

func (e *mockTimeoutError) Error() string   { return "mock error" }
func (e *mockTimeoutError) Timeout() bool   { return e.timeout }
func (e *mockTimeoutError) Temporary() bool { return e.temporary }
