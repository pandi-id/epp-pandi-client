package epp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

const fakeInfoWithAuthInfo = `<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0"><response><result code="1000"><msg>Command completed successfully</msg></result><resData><domain:infData xmlns:domain="urn:ietf:params:xml:ns:domain-1.0"><domain:name>example.id</domain:name><domain:roid>D1-ID</domain:roid><domain:clID>user</domain:clID><domain:authInfo><domain:pw>response-secret</domain:pw></domain:authInfo></domain:infData></resData><trID><clTRID>%s</clTRID><svTRID>SV-3</svTRID></trID></response></epp>`

// TestSendDebugLogRedactsPasswords verifies the debug log of a session never
// carries the login password or an authInfo password, in requests or in
// responses. RFC 5730 Section 2.9.1.1, RFC 5731 Section 2.6.
func TestSendDebugLogRedactsPasswords(t *testing.T) {
	srv := newFakeEPPServerWithResponder(t, func(req []byte) []byte {
		if !bytes.Contains(req, []byte("<info>")) {
			return nil
		}
		return []byte(fmt.Sprintf(fakeInfoWithAuthInfo, extractBetween(req, "<clTRID>", "</clTRID>")))
	})
	core, logs := observer.New(zap.DebugLevel)
	c, err := NewClient(srv.clientOpts(WithLogger(zap.New(core)))...)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Connect(srv.Addr); err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = c.Close() }()

	ctx := context.Background()
	if _, err := c.Login(ctx, "user", "login-secret"); err != nil {
		t.Fatalf("login: %v", err)
	}
	transfer := &frames.DomainTransferTypeCommand{}
	transfer.SetDomain("example.id")
	transfer.SetAuthInfo("request-secret")
	transfer.SetOperation(frames.TransferOpRequest)
	if _, err := c.TransferDomain(ctx, transfer); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	info := &frames.DomainInfoType{}
	info.SetDomain("example.id")
	raw, err := c.InfoDomain(ctx, info)
	if err != nil {
		t.Fatalf("info: %v", err)
	}
	if !strings.Contains(string(raw), "response-secret") {
		t.Fatal("redaction must only affect the log, not the returned response")
	}

	markers := 0
	for _, e := range logs.All() {
		for _, secret := range []string{"login-secret", "request-secret", "response-secret"} {
			if strings.Contains(e.Message, secret) {
				t.Errorf("debug log leaks %q:\n%s", secret, e.Message)
			}
		}
		markers += strings.Count(e.Message, "***REDACTED***")
	}
	if markers != 3 {
		t.Errorf("expected 3 redacted passwords (login, transfer, info response), got %d", markers)
	}
}

// TestClientSessionAgainstFakeServer exercises connect → login → command → logout
// over a real TLS socket. RFC 5730 Section 2.9.1 / RFC 5734 Section 2.
func TestClientSessionAgainstFakeServer(t *testing.T) {
	srv := newFakeEPPServer(t)

	c, err := NewClient(srv.clientOpts()...)
	if err != nil {
		t.Fatal(err)
	}
	greeting, err := c.Connect(srv.Addr)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if !strings.Contains(string(greeting), "<svID>fake EPP</svID>") {
		t.Fatalf("unexpected greeting: %s", greeting)
	}

	ctx := context.Background()
	raw, err := c.Login(ctx, "user", "pass-word")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if !strings.Contains(string(raw), `code="1000"`) {
		t.Fatalf("login response: %s", raw)
	}

	check := &frames.DomainCheckType{}
	check.SetMultiDomain([]string{"example.id"})
	raw, err = c.CheckDomain(ctx, check)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	// The fake server echoes clTRID; prove the generator injected one.
	if !strings.Contains(string(raw), "<clTRID>TEST-") {
		t.Fatalf("clTRID not echoed: %s", raw)
	}

	raw, err = c.Logout(ctx)
	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	if !strings.Contains(string(raw), `code="1500"`) {
		t.Fatalf("logout response: %s", raw)
	}
	// RFC 5730 §2.9.1.2: 1500 ends the session; the client drops the connection itself.
	if c.IsConnected() {
		t.Error("IsConnected should be false after a 1500 logout response")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Send(ctx, []byte("<x/>")); !errors.Is(err, ErrNotConnected) {
		t.Errorf("Send after close: %v", err)
	}
}

// TestSessionPoolDoRetriesLostSession verifies Do replaces a session the
// server closed (here via logout → 1500) and retries once.
func TestSessionPoolDoRetriesLostSession(t *testing.T) {
	srv := newFakeEPPServer(t)
	pool, err := NewSessionPool(srv.Addr, "user", "pass-word", PoolConfig{MinSessions: 1, MaxSessions: 1}, srv.clientOpts()...)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pool.Close() }()

	calls := 0
	err = pool.Do(context.Background(), func(ctx context.Context, c *Client) error {
		calls++
		if calls == 1 {
			// Simulate the server ending the session mid-work.
			if _, err := c.Logout(ctx); err != nil {
				return err
			}
			return errors.New("session dropped")
		}
		check := &frames.DomainCheckType{}
		check.SetMultiDomain([]string{"x.id"})
		_, err := c.CheckDomain(ctx, check)
		return err
	})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if calls != 2 {
		t.Fatalf("fn called %d times, want 2", calls)
	}
	if srv.Sessions.Load() != 2 {
		t.Fatalf("server saw %d sessions, want 2 (one replaced)", srv.Sessions.Load())
	}

	// A plain error on a healthy session is not retried.
	calls = 0
	err = pool.Do(context.Background(), func(ctx context.Context, c *Client) error {
		calls++
		return errors.New("business error")
	})
	if err == nil || calls != 1 {
		t.Fatalf("expected single failing call, got err=%v calls=%d", err, calls)
	}
}

// TestSendIsSerialized verifies that concurrent Send calls on one Client do not
// interleave frames (RFC 5734 Section 4: one command in flight per session).
func TestSendIsSerialized(t *testing.T) {
	srv := newFakeEPPServer(t)
	srv.Delay = 5 * time.Millisecond

	c, err := NewClient(srv.clientOpts()...)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Connect(srv.Addr); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()

	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			check := &frames.DomainCheckType{}
			check.SetMultiDomain([]string{"x.id"})
			_, err := c.CheckDomain(context.Background(), check)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent send failed: %v", err)
		}
	}
	if got := srv.Commands.Load(); got != 20 {
		t.Fatalf("server answered %d commands, want 20", got)
	}
}

// TestSessionPoolLifecycle covers acquire/release reuse, growth up to
// MaxSessions, ErrPoolExhausted on timeout, and logout on Close.
func TestSessionPoolLifecycle(t *testing.T) {
	srv := newFakeEPPServer(t)

	pool, err := NewSessionPool(srv.Addr, "user", "pass-word", PoolConfig{
		MinSessions:    1,
		MaxSessions:    2,
		AcquireTimeout: 200 * time.Millisecond,
		HealthCheckFunc: func(c *Client) bool {
			return c.IsConnected()
		},
	}, srv.clientOpts()...)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}

	ctx := context.Background()

	s1, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire 1: %v", err)
	}
	s2, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire 2 (grow): %v", err)
	}
	if st := pool.Stats(); st.Active != 2 || st.Idle != 0 {
		t.Fatalf("stats after 2 acquires = %+v", st)
	}

	// Pool is at capacity and nothing is released: must time out, not grow.
	_, err = pool.Acquire(ctx)
	if !errors.Is(err, ErrPoolExhausted) {
		t.Fatalf("expected ErrPoolExhausted, got %v", err)
	}

	if err := s1.Release(); err != nil {
		t.Fatal(err)
	}
	if err := s1.Release(); err == nil {
		t.Error("double release should fail")
	}

	s3, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire after release: %v", err)
	}
	if s3 != s1 {
		t.Error("expected the released session to be reused")
	}
	if srv.Sessions.Load() != 2 {
		t.Errorf("server saw %d sessions, want 2", srv.Sessions.Load())
	}

	_ = s2.Release()
	_ = s3.Release()

	if err := pool.Close(); err != nil {
		t.Fatal(err)
	}
	// Both idle sessions must have been logged out (RFC 5730 §2.9.1.2).
	deadline := time.Now().Add(time.Second)
	for srv.Logouts.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := srv.Logouts.Load(); got != 2 {
		t.Errorf("server saw %d logouts, want 2", got)
	}
	if _, err := pool.Acquire(ctx); !errors.Is(err, ErrPoolClosed) {
		t.Errorf("acquire after close: %v", err)
	}
}

// TestSessionPoolReleaseAfterClose verifies that releasing a checked-out
// session after Close() closes it instead of panicking on a closed channel.
func TestSessionPoolReleaseAfterClose(t *testing.T) {
	srv := newFakeEPPServer(t)
	pool, err := NewSessionPool(srv.Addr, "user", "pass-word", PoolConfig{MinSessions: 1, MaxSessions: 1}, srv.clientOpts()...)
	if err != nil {
		t.Fatal(err)
	}
	s, err := pool.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := pool.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Release(); err != nil {
		t.Fatalf("release after close: %v", err)
	}
	if s.Client.IsConnected() {
		t.Error("session should be closed after release into a closed pool")
	}
}

// TestSessionPoolMaxIdleTime verifies idle sessions are discarded on release.
func TestSessionPoolMaxIdleTime(t *testing.T) {
	srv := newFakeEPPServer(t)
	pool, err := NewSessionPool(srv.Addr, "user", "pass-word", PoolConfig{
		MinSessions: 0, MaxSessions: 1, MaxIdleTime: 20 * time.Millisecond,
	}, srv.clientOpts()...)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pool.Close() }()

	s, err := pool.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond) // held longer than MaxIdleTime since checkout
	if err := s.Release(); err != nil {
		t.Fatal(err)
	}
	if st := pool.Stats(); st.Active != 0 || st.Idle != 0 {
		t.Errorf("idle session should have been discarded, stats=%+v", st)
	}
}
