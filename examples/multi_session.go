package examples

import (
	"context"
	"encoding/xml"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// MultiSessionResult is one domain check outcome produced by a pool worker.
type MultiSessionResult struct {
	Domain    string
	Available bool
	Reason    string
	Worker    int
	Latency   time.Duration
	Err       error
}

// MultiSession runs domain <check> commands concurrently over a SessionPool.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
//
// Each pooled session is a separate TLS connection with its own login
// (RFC 5734 Section 2 / RFC 5730 Section 2.9.1.1). A single *epp.Client is NOT
// safe for concurrent use: EPP is strictly one command in flight per session
// (RFC 5734 Section 4), so concurrency must come from multiple sessions.
//
// sessions: number of connections kept open (MinSessions = MaxSessions).
// workers:  number of goroutines sharing those sessions.
// The pool's Close() logs out and closes every idle session.
func MultiSession(domains []string, sessions, workers int) ([]MultiSessionResult, error) {
	if sessions <= 0 {
		sessions = 2
	}
	if workers <= 0 {
		workers = sessions
	}

	addr := net.JoinHostPort(HOST, PORT)

	pool, err := epp.NewSessionPool(
		addr,
		USERNAME,
		PASSWORD,
		epp.PoolConfig{
			MinSessions:    sessions,
			MaxSessions:    sessions,
			MaxIdleTime:    5 * time.Minute,
			AcquireTimeout: 30 * time.Second,
			HealthCheckFunc: func(c *epp.Client) bool {
				return c.IsConnected()
			},
		},
		// Every session in the pool is built with these options.
		epp.WithStaticCertificate(CERTPATH, KEYPATH),
		epp.WithInsecureSkipVerify(INSECURE_SKIP_VERIFY),
		epp.WithTransactionID("POOL"),
		epp.WithDebug(DEBUG),
	)
	if err != nil {
		return nil, fmt.Errorf("create session pool: %w", err)
	}
	defer func() { _ = pool.Close() }()

	fmt.Printf("Pool ready: %d session(s), %d worker(s), %d domain(s)\n", sessions, workers, len(domains))

	jobs := make(chan string)
	results := make(chan MultiSessionResult)

	var wg sync.WaitGroup
	for w := 1; w <= workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for domain := range jobs {
				results <- checkOne(pool, workerID, domain)
			}
		}(w)
	}

	go func() {
		for _, d := range domains {
			jobs <- d
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	var out []MultiSessionResult
	for r := range results {
		out = append(out, r)
		if r.Err != nil {
			fmt.Printf("[worker %d] %-30s ERROR %v\n", r.Worker, r.Domain, r.Err)
			continue
		}
		state := "unavailable"
		if r.Available {
			state = "available"
		}
		reason := ""
		if r.Reason != "" {
			reason = " (" + r.Reason + ")"
		}
		fmt.Printf("[worker %d] %-30s %s%s  %s\n", r.Worker, r.Domain, state, reason, r.Latency.Round(time.Millisecond))
	}

	st := pool.Stats()
	fmt.Printf("Pool stats: active=%d idle=%d max=%d\n", st.Active, st.Idle, st.MaxSize)
	return out, nil
}

// checkOne acquires a session from the pool, runs one domain <check>, and
// releases the session back to the pool.
func checkOne(pool *epp.SessionPool, workerID int, domain string) MultiSessionResult {
	res := MultiSessionResult{Domain: domain, Worker: workerID}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	session, err := pool.Acquire(ctx)
	if err != nil {
		res.Err = fmt.Errorf("acquire session: %w", err)
		return res
	}
	defer func() { _ = session.Release() }()

	cmd := &frames.DomainCheckType{}
	cmd.SetMultiDomain([]string{domain})

	start := time.Now()
	raw, err := session.Client.CheckDomain(ctx, cmd)
	res.Latency = time.Since(start)
	if err != nil {
		res.Err = err
		return res
	}

	resp := frames.Response{ResultData: &frames.DomainCheckDataType{}}
	if err := xml.Unmarshal(raw, &resp); err != nil {
		res.Err = fmt.Errorf("decode: %w", err)
		return res
	}
	if len(resp.Result) == 0 || resp.Result[0].Code != 1000 {
		res.Err = fmt.Errorf("EPP result %d: %s", resp.Result[0].Code, resp.Result[0].Message)
		return res
	}

	for _, cd := range resp.ResultData.(*frames.DomainCheckDataType).CheckData.CheckDomain {
		res.Available = cd.Name.Available
		res.Reason = cd.Reason
	}
	return res
}
