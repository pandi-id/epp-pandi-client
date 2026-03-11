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
		session, err := pool.createSession(context.Background())
		if err != nil {
			pool.Close()
			return nil, fmt.Errorf("failed to initialize pool: %w", err)
		}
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
		client.Close()
		return nil, err
	}

	p.mu.Lock()
	p.activeConn++
	p.mu.Unlock()

	return &PooledSession{
		Client:   client,
		pool:     p,
		lastUsed: time.Now(),
		inUse:    true,
	}, nil
}

func (p *SessionPool) Acquire(ctx context.Context) (*PooledSession, error) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, ErrPoolClosed
	}
	p.mu.RUnlock()

	acquireCtx, cancel := context.WithTimeout(ctx, p.config.AcquireTimeout)
	defer cancel()

	select {
	case session := <-p.sessions:
		session.mu.Lock()
		session.inUse = true
		session.lastUsed = time.Now()
		session.mu.Unlock()

		if p.config.HealthCheckFunc != nil && !p.config.HealthCheckFunc(session.Client) {
			session.Client.Close()
			p.mu.Lock()
			p.activeConn--
			p.mu.Unlock()
			return p.Acquire(ctx)
		}

		return session, nil

	case <-acquireCtx.Done():
		p.mu.RLock()
		canCreate := p.activeConn < p.config.MaxSessions
		p.mu.RUnlock()

		if canCreate {
			return p.createSession(ctx)
		}
		return nil, ErrPoolTimeout

	default:
		p.mu.RLock()
		canCreate := p.activeConn < p.config.MaxSessions
		p.mu.RUnlock()

		if canCreate {
			return p.createSession(ctx)
		}

		select {
		case session := <-p.sessions:
			session.mu.Lock()
			session.inUse = true
			session.lastUsed = time.Now()
			session.mu.Unlock()
			return session, nil
		case <-acquireCtx.Done():
			return nil, ErrPoolTimeout
		}
	}
}

func (s *PooledSession) Release() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.inUse {
		return errors.New("session not in use")
	}

	s.inUse = false
	s.lastUsed = time.Now()

	if s.pool.closed {
		s.Client.Close()
		return nil
	}

	idleTime := time.Since(s.lastUsed)
	if idleTime > s.pool.config.MaxIdleTime {
		s.Client.Close()
		s.pool.mu.Lock()
		s.pool.activeConn--
		s.pool.mu.Unlock()
		return nil
	}

	select {
	case s.pool.sessions <- s:
		return nil
	default:
		s.Client.Close()
		s.pool.mu.Lock()
		s.pool.activeConn--
		s.pool.mu.Unlock()
		return nil
	}
}

func (p *SessionPool) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.mu.Unlock()

	close(p.sessions)

	for session := range p.sessions {
		if session.Client != nil {
			session.Client.Logout(context.Background())
			session.Client.Close()
		}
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
