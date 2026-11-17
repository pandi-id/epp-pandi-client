package epp

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrPoolClosed    = errors.New("session pool is closed")
	ErrPoolExhausted = errors.New("session pool exhausted")
	ErrPoolTimeout   = errors.New("timed out waiting for session")
)

type PoolConfig struct {
	MinSessions     int
	MaxSessions     int
	MaxIdleTime     time.Duration
	AcquireTimeout  time.Duration
	HealthCheckFunc func(*Client) bool
}

// SessionPool keeps a bounded set of connected and authenticated Clients.
// Each pooled Client is its own TLS connection and EPP session, so commands on
// different sessions may run concurrently (RFC 5734 Section 4 allows only one
// command in flight per session).
type SessionPool struct {
	config     PoolConfig
	addr       string
	username   string
	password   string
	options    []ClientOption
	sessions   chan *PooledSession
	mu         sync.RWMutex
	closed     bool
	activeConn int
}

// maxHealthCheckRetries bounds how many unhealthy sessions Acquire discards
// before giving up, so a permanently failing HealthCheckFunc cannot recurse forever.
const maxHealthCheckRetries = 3

type PooledSession struct {
	Client   *Client
	pool     *SessionPool
	lastUsed time.Time
	inUse    bool
	mu       sync.Mutex
}

func NewSessionPool(addr, username, password string, config PoolConfig, opts ...ClientOption) (*SessionPool, error) {
	if config.MinSessions < 0 {
		config.MinSessions = 1
	}
	if config.MaxSessions <= 0 {
		config.MaxSessions = 10
	}
	if config.MaxSessions < config.MinSessions {
		return nil, fmt.Errorf("MaxSessions (%d) must be >= MinSessions (%d)", config.MaxSessions, config.MinSessions)
	}
	if config.MaxIdleTime <= 0 {
		config.MaxIdleTime = 10 * time.Minute
	}
	if config.AcquireTimeout <= 0 {
		config.AcquireTimeout = 30 * time.Second
	}

	pool := &SessionPool{
		config:   config,
		addr:     addr,
		username: username,
		password: password,
		options:  opts,
		sessions: make(chan *PooledSession, config.MaxSessions),
	}

	for i := 0; i < config.MinSessions; i++ {
		pool.reserveSlot()
		session, err := pool.createSession(context.Background())
		if err != nil {
			pool.releaseSlot()
			_ = pool.Close()
			return nil, fmt.Errorf("failed to initialize pool: %w", err)
		}
		session.inUse = false
		pool.sessions <- session
	}

	return pool, nil
}

func (p *SessionPool) createSession(ctx context.Context) (*PooledSession, error) {
	client, err := NewClient(p.options...)
	if err != nil {
		return nil, err
	}

	if _, err := client.Connect(p.addr); err != nil {
		return nil, err
	}

	if _, err := client.Login(ctx, p.username, p.password); err != nil {
		_ = client.Close()
		return nil, err
	}

	return &PooledSession{
		Client:   client,
		pool:     p,
		lastUsed: time.Now(),
		inUse:    true,
	}, nil
}

// Acquire returns a ready session, creating one if the pool is below
// MaxSessions, or waiting up to AcquireTimeout for one to be released.
// Returns ErrPoolClosed, ErrPoolExhausted (no capacity and nothing released in
// time) or the context's error.
func (p *SessionPool) Acquire(ctx context.Context) (*PooledSession, error) {
	return p.acquire(ctx, 0)
}

func (p *SessionPool) acquire(ctx context.Context, healthRetries int) (*PooledSession, error) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, ErrPoolClosed
	}
	p.mu.RUnlock()

	// Fast path: an idle session is available right now.
	select {
	case session, ok := <-p.sessions:
		if !ok {
			return nil, ErrPoolClosed
		}
		return p.checkout(ctx, session, healthRetries)
	default:
	}

	// No idle session: grow the pool if allowed.
	if p.reserveSlot() {
		session, err := p.createSession(ctx)
		if err != nil {
			p.releaseSlot()
			return nil, err
		}
		return session, nil
	}

	// At capacity: wait for a release.
	acquireCtx, cancel := context.WithTimeout(ctx, p.config.AcquireTimeout)
	defer cancel()

	select {
	case session, ok := <-p.sessions:
		if !ok {
			return nil, ErrPoolClosed
		}
		return p.checkout(ctx, session, healthRetries)
	case <-acquireCtx.Done():
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %w", ErrPoolExhausted, ErrPoolTimeout)
	}
}

// checkout marks an idle session as in use after running the optional health check.
func (p *SessionPool) checkout(ctx context.Context, session *PooledSession, healthRetries int) (*PooledSession, error) {
	if p.config.HealthCheckFunc != nil && !p.config.HealthCheckFunc(session.Client) {
		_ = session.Client.Close()
		p.releaseSlot()
		if healthRetries >= maxHealthCheckRetries {
			return nil, fmt.Errorf("%w: %d consecutive sessions failed health check", ErrPoolExhausted, healthRetries+1)
		}
		return p.acquire(ctx, healthRetries+1)
	}

	session.mu.Lock()
	session.inUse = true
	session.lastUsed = time.Now()
	session.mu.Unlock()
	return session, nil
}

// reserveSlot atomically claims capacity for a new connection.
func (p *SessionPool) reserveSlot() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.activeConn >= p.config.MaxSessions {
		return false
	}
	p.activeConn++
	return true
}

// releaseSlot gives back capacity after a connection is closed.
func (p *SessionPool) releaseSlot() {
	p.mu.Lock()
	if p.activeConn > 0 {
		p.activeConn--
	}
	p.mu.Unlock()
}

// Release returns the session to the pool. A session that is no longer
// connected, has been idle longer than MaxIdleTime, or belongs to a closed
// pool is logged out and closed instead of being reused.
func (s *PooledSession) Release() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.inUse {
		return errors.New("session not in use")
	}
	s.inUse = false

	// Idle time is measured from the previous checkout, before we reset it.
	idle := time.Since(s.lastUsed)
	s.lastUsed = time.Now()

	p := s.pool
	p.mu.RLock()
	closed := p.closed
	p.mu.RUnlock()

	if closed || !s.Client.IsConnected() || idle > p.config.MaxIdleTime {
		s.discard()
		return nil
	}

	// Hold the pool lock while sending so Close() cannot close the channel
	// between our check and the send.
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		s.discardLocked()
		return nil
	}
	select {
	case p.sessions <- s:
	default:
		s.discardLocked()
	}
	return nil
}

// discard logs out, closes and forgets the session.
func (s *PooledSession) discard() {
	s.discardLocked()
	s.pool.releaseSlot()
}

// discardLocked is discard without touching the pool mutex (caller holds it
// or will call releaseSlot itself).
func (s *PooledSession) discardLocked() {
	if s.Client != nil && s.Client.IsConnected() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, _ = s.Client.Logout(ctx)
		cancel()
		_ = s.Client.Close()
	}
}

// Do acquires a session, runs fn with it, and releases it. If fn fails and the
// session was lost meanwhile (transport error, or a 1500/2500/2501/2502
// result that made the server close the connection), the session is discarded
// and fn is retried once on a fresh session. Only use Do for operations that
// are safe to repeat, or make fn idempotent (e.g. check/info/poll).
func (p *SessionPool) Do(ctx context.Context, fn func(ctx context.Context, c *Client) error) error {
	const attempts = 2
	var lastErr error
	for i := 0; i < attempts; i++ {
		session, err := p.Acquire(ctx)
		if err != nil {
			return err
		}
		err = fn(ctx, session.Client)
		lost := !session.Client.IsConnected()
		_ = session.Release() // discards the session automatically when lost
		if err == nil {
			return nil
		}
		lastErr = err
		if !lost || ctx.Err() != nil {
			return err
		}
	}
	return fmt.Errorf("session lost twice: %w", lastErr)
}

// Close logs out and closes every idle session and marks the pool closed.
// Sessions still checked out are closed when they are released.
func (p *SessionPool) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	close(p.sessions)
	p.mu.Unlock()

	for session := range p.sessions {
		session.discardLocked()
		p.releaseSlot()
	}

	return nil
}

func (p *SessionPool) Stats() PoolStats {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return PoolStats{
		Active:   p.activeConn,
		Idle:     len(p.sessions),
		MaxSize:  p.config.MaxSessions,
		IsClosed: p.closed,
	}
}

type PoolStats struct {
	Active   int
	Idle     int
	MaxSize  int
	IsClosed bool
}
