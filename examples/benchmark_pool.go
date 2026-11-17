package examples

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
)

type PoolBenchmarkResult struct {
	TotalRequests     int64
	SuccessRequests   int64
	FailedRequests    int64
	PoolAcquireErrors int64
	TotalDuration     time.Duration
	MinLatency        time.Duration
	MaxLatency        time.Duration
	AvgLatency        time.Duration
	RequestsPerSec    float64
	PoolStats         string
}

type PoolBenchmarkConfig struct {
	MinSessions       int
	MaxSessions       int
	MaxIdleTime       time.Duration
	ConcurrentWorkers int
	RequestsPerWorker int
	RateLimit         float64
	Operation         string
	Domain            string
	Timeout           time.Duration
}

func RunPoolLoadTest(config PoolBenchmarkConfig) (*PoolBenchmarkResult, error) {
	fmt.Printf("\n=== EPP Session Pool Load Test Configuration ===\n")
	fmt.Printf("Pool Min Sessions: %d\n", config.MinSessions)
	fmt.Printf("Pool Max Sessions: %d\n", config.MaxSessions)
	fmt.Printf("Max Idle Time: %v\n", config.MaxIdleTime)
	fmt.Printf("Concurrent Workers: %d\n", config.ConcurrentWorkers)
	fmt.Printf("Requests per Worker: %d\n", config.RequestsPerWorker)
	fmt.Printf("Rate Limit: %.2f req/sec\n", config.RateLimit)
	fmt.Printf("Operation: %s\n", config.Operation)
	fmt.Printf("Timeout: %v\n", config.Timeout)
	fmt.Printf("\nInitializing session pool...\n")

	addr := fmt.Sprintf("%s:%s", HOST, PORT)

	poolConfig := epp.PoolConfig{
		MinSessions:    config.MinSessions,
		MaxSessions:    config.MaxSessions,
		MaxIdleTime:    config.MaxIdleTime,
		AcquireTimeout: 5 * time.Second,
	}

	pool, err := epp.NewSessionPool(
		addr,
		USERNAME,
		PASSWORD,
		poolConfig,
		epp.WithStaticCertificate(CERTPATH, KEYPATH),
		epp.WithInsecureSkipVerify(INSECURE_SKIP_VERIFY),
		epp.WithRateLimit(config.RateLimit, 1),
		epp.WithTransactionID("POOL"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create session pool: %w", err)
	}
	defer func() { _ = pool.Close() }()

	fmt.Printf("Session pool initialized successfully\n\n")

	result := &PoolBenchmarkResult{
		MinLatency: time.Hour,
	}

	var wg sync.WaitGroup
	var totalLatency int64
	var latencyMutex sync.Mutex

	startTime := time.Now()

	for i := 0; i < config.ConcurrentWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < config.RequestsPerWorker; j++ {
				ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)

				reqStart := time.Now()

				session, err := pool.Acquire(ctx)
				if err != nil {
					atomic.AddInt64(&result.PoolAcquireErrors, 1)
					atomic.AddInt64(&result.FailedRequests, 1)
					log.Printf("Worker %d Request %d: Failed to acquire session: %v", workerID, j+1, err)
					cancel()
					continue
				}

				err = performOperation(ctx, session.Client, config.Operation, config.Domain)

				_ = session.Release()

				reqLatency := time.Since(reqStart)

				atomic.AddInt64(&result.TotalRequests, 1)

				if err != nil {
					atomic.AddInt64(&result.FailedRequests, 1)
					log.Printf("Worker %d Request %d: Operation failed - %v", workerID, j+1, err)
				} else {
					atomic.AddInt64(&result.SuccessRequests, 1)

					latencyMutex.Lock()
					if reqLatency < result.MinLatency {
						result.MinLatency = reqLatency
					}
					if reqLatency > result.MaxLatency {
						result.MaxLatency = reqLatency
					}
					latencyMutex.Unlock()

					atomic.AddInt64(&totalLatency, int64(reqLatency))
				}

				cancel()

				if (j+1)%10 == 0 {
					fmt.Printf("Worker %d: Completed %d/%d requests\n", workerID, j+1, config.RequestsPerWorker)
				}
			}
		}(i)
	}

	wg.Wait()

	result.TotalDuration = time.Since(startTime)

	if result.SuccessRequests > 0 {
		result.AvgLatency = time.Duration(totalLatency / result.SuccessRequests)
	}

	result.RequestsPerSec = float64(result.TotalRequests) / result.TotalDuration.Seconds()

	stats := pool.Stats()
	result.PoolStats = fmt.Sprintf("Active: %d, Idle: %d, Max: %d, Closed: %v",
		stats.Active, stats.Idle, stats.MaxSize, stats.IsClosed)

	printPoolBenchmarkResults(result)

	return result, nil
}

func printPoolBenchmarkResults(result *PoolBenchmarkResult) {
	fmt.Printf("\n=== Session Pool Load Test Results ===\n")
	fmt.Printf("Total Requests:      %d\n", result.TotalRequests)
	fmt.Printf("Successful:          %d (%.2f%%)\n", result.SuccessRequests, float64(result.SuccessRequests)/float64(result.TotalRequests)*100)
	fmt.Printf("Failed:              %d (%.2f%%)\n", result.FailedRequests, float64(result.FailedRequests)/float64(result.TotalRequests)*100)
	fmt.Printf("Pool Acquire Errors: %d\n", result.PoolAcquireErrors)
	fmt.Printf("\nPerformance Metrics:\n")
	fmt.Printf("Total Duration:      %v\n", result.TotalDuration)
	fmt.Printf("Requests/sec:        %.2f\n", result.RequestsPerSec)
	fmt.Printf("Min Latency:         %v\n", result.MinLatency)
	fmt.Printf("Max Latency:         %v\n", result.MaxLatency)
	fmt.Printf("Avg Latency:         %v\n", result.AvgLatency)
	fmt.Printf("\nSession Pool Stats:\n")
	fmt.Printf("%s\n", result.PoolStats)
	fmt.Printf("\n=== End of Results ===\n")
}

func BenchmarkPoolCheckDomainLight() {
	config := PoolBenchmarkConfig{
		MinSessions:       2,
		MaxSessions:       5,
		MaxIdleTime:       5 * time.Minute,
		ConcurrentWorkers: 10,
		RequestsPerWorker: 10,
		RateLimit:         20.0,
		Operation:         "check",
		Domain:            "example.id",
		Timeout:           30 * time.Second,
	}

	_, _ = RunPoolLoadTest(config)
}

func BenchmarkPoolCheckDomainMedium() {
	config := PoolBenchmarkConfig{
		MinSessions:       3,
		MaxSessions:       10,
		MaxIdleTime:       5 * time.Minute,
		ConcurrentWorkers: 20,
		RequestsPerWorker: 20,
		RateLimit:         50.0,
		Operation:         "check",
		Domain:            "example.id",
		Timeout:           30 * time.Second,
	}

	_, _ = RunPoolLoadTest(config)
}

func BenchmarkPoolCheckDomainHeavy() {
	config := PoolBenchmarkConfig{
		MinSessions:       5,
		MaxSessions:       20,
		MaxIdleTime:       10 * time.Minute,
		ConcurrentWorkers: 50,
		RequestsPerWorker: 50,
		RateLimit:         100.0,
		Operation:         "check",
		Domain:            "example.id",
		Timeout:           60 * time.Second,
	}

	_, _ = RunPoolLoadTest(config)
}

func BenchmarkPoolInfoDomainMedium() {
	config := PoolBenchmarkConfig{
		MinSessions:       3,
		MaxSessions:       10,
		MaxIdleTime:       5 * time.Minute,
		ConcurrentWorkers: 20,
		RequestsPerWorker: 20,
		RateLimit:         50.0,
		Operation:         "info",
		Domain:            "example.id",
		Timeout:           30 * time.Second,
	}

	_, _ = RunPoolLoadTest(config)
}

func BenchmarkPoolHelloHeavy() {
	config := PoolBenchmarkConfig{
		MinSessions:       5,
		MaxSessions:       15,
		MaxIdleTime:       5 * time.Minute,
		ConcurrentWorkers: 30,
		RequestsPerWorker: 100,
		RateLimit:         200.0,
		Operation:         "hello",
		Domain:            "",
		Timeout:           30 * time.Second,
	}

	_, _ = RunPoolLoadTest(config)
}
