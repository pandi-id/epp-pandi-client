package examples

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/epp"
	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// RateLimitBenchmarkResult holds results for rate limiting comparison tests.
// RFC 5730: EPP implementations should handle rate limiting to prevent server overload.
type RateLimitBenchmarkResult struct {
	RateLimit       float64
	TotalRequests   int64
	SuccessRequests int64
	FailedRequests  int64
	TotalDuration   time.Duration
	MinLatency      time.Duration
	MaxLatency      time.Duration
	AvgLatency      time.Duration
	RequestsPerSec  float64
	ThrottledCount  int64
}

// CompareRateLimits tests different rate limit configurations and compares their performance.
// Demonstrates the impact of rate limiting on throughput and latency.
// RFC 5734: EPP servers may enforce rate limits to prevent abuse.
func CompareRateLimits() {
	fmt.Println("\n=== EPP Rate Limit Comparison Benchmark ===")
	fmt.Println("Testing different rate limits with identical workload")
	fmt.Println("Workload: 10 concurrent clients × 20 requests = 200 total requests")

	rateLimits := []float64{10, 50, 100, 200, 0} // 0 = no rate limit

	results := make([]*RateLimitBenchmarkResult, len(rateLimits))

	for i, rateLimit := range rateLimits {
		fmt.Printf("\n--- Test %d/%d: Rate Limit %.0f req/sec ---\n", i+1, len(rateLimits), rateLimit)

		result, err := runRateLimitTest(rateLimit, 10, 20)
		if err != nil {
			log.Printf("Test failed: %v", err)
			continue
		}

		results[i] = result
		time.Sleep(2 * time.Second) // Cooldown between tests
	}

	printRateLimitComparison(results)
}

func runRateLimitTest(rateLimit float64, concurrentClients int, requestsPerClient int) (*RateLimitBenchmarkResult, error) {
	addr := fmt.Sprintf("%s:%s", HOST, PORT)

	result := &RateLimitBenchmarkResult{
		RateLimit:  rateLimit,
		MinLatency: time.Hour,
	}

	var wg sync.WaitGroup
	var totalLatency int64
	var latencyMutex sync.Mutex

	startTime := time.Now()

	for i := 0; i < concurrentClients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()

			clientOpts := []epp.ClientOption{
				epp.WithStaticCertificate(CERTPATH, KEYPATH),
				epp.WithInsecureSkipVerify(INSECURE_SKIP_VERIFY),
			}
			if rateLimit > 0 {
				clientOpts = append(clientOpts, epp.WithRateLimit(rateLimit, 1))
			}
			clientOpts = append(clientOpts, epp.WithTransactionID(fmt.Sprintf("RL%d", clientID)))

			client, err := epp.NewClient(clientOpts...)
			if err != nil {
				log.Printf("Client %d: Failed to create client: %v", clientID, err)
				atomic.AddInt64(&result.FailedRequests, int64(requestsPerClient))
				return
			}

			if _, err := client.Connect(addr); err != nil {
				log.Printf("Client %d: Connection failed: %v", clientID, err)
				atomic.AddInt64(&result.FailedRequests, int64(requestsPerClient))
				return
			}
			defer func() { _ = client.Close() }()

			ctx := context.Background()
			if _, err := client.Login(ctx, USERNAME, PASSWORD); err != nil {
				log.Printf("Client %d: Login failed: %v", clientID, err)
				atomic.AddInt64(&result.FailedRequests, int64(requestsPerClient))
				return
			}
			defer func() { _, _ = client.Logout(ctx) }()

			for j := 0; j < requestsPerClient; j++ {
				reqStart := time.Now()

				domain := &frames.DomainCheckType{
					Check: frames.DomainCheck{
						Names: []string{"example.id"},
					},
				}

				_, err := client.CheckDomain(ctx, domain)

				reqLatency := time.Since(reqStart)

				atomic.AddInt64(&result.TotalRequests, 1)

				if err != nil {
					atomic.AddInt64(&result.FailedRequests, 1)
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

				// Detect throttling: if latency significantly higher than expected
				expectedMinLatency := time.Duration(float64(time.Second) / rateLimit)
				if rateLimit > 0 && reqLatency > expectedMinLatency*2 {
					atomic.AddInt64(&result.ThrottledCount, 1)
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

	printSingleRateLimitResult(result)

	return result, nil
}

func printSingleRateLimitResult(result *RateLimitBenchmarkResult) {
	rateLimitStr := "Unlimited"
	if result.RateLimit > 0 {
		rateLimitStr = fmt.Sprintf("%.0f req/sec", result.RateLimit)
	}

	fmt.Printf("\nRate Limit: %s\n", rateLimitStr)
	fmt.Printf("Total Requests:   %d\n", result.TotalRequests)
	fmt.Printf("Successful:       %d (%.2f%%)\n", result.SuccessRequests, float64(result.SuccessRequests)/float64(result.TotalRequests)*100)
	fmt.Printf("Failed:           %d\n", result.FailedRequests)
	fmt.Printf("Total Duration:   %v\n", result.TotalDuration)
	fmt.Printf("Throughput:       %.2f req/sec\n", result.RequestsPerSec)
	fmt.Printf("Min Latency:      %v\n", result.MinLatency)
	fmt.Printf("Max Latency:      %v\n", result.MaxLatency)
	fmt.Printf("Avg Latency:      %v\n", result.AvgLatency)
	fmt.Printf("Throttled Reqs:   %d\n", result.ThrottledCount)
}

func printRateLimitComparison(results []*RateLimitBenchmarkResult) {
	fmt.Printf("\n\n=== Rate Limit Comparison Summary ===\n\n")
	fmt.Printf("%-15s | %-10s | %-12s | %-10s | %-10s | %-10s\n",
		"Rate Limit", "Success", "Duration", "Throughput", "Avg Latency", "Throttled")
	fmt.Println("----------------+------------+--------------+------------+------------+------------")

	for _, result := range results {
		if result == nil {
			continue
		}

		rateLimitStr := "Unlimited"
		if result.RateLimit > 0 {
			rateLimitStr = fmt.Sprintf("%.0f req/sec", result.RateLimit)
		}

		fmt.Printf("%-15s | %10d | %12v | %8.2f/s | %10v | %10d\n",
			rateLimitStr,
			result.SuccessRequests,
			result.TotalDuration.Round(time.Millisecond),
			result.RequestsPerSec,
			result.AvgLatency.Round(time.Millisecond),
			result.ThrottledCount,
		)
	}

	fmt.Println("\n=== Analysis ===")
	fmt.Println("Key Observations:")
	fmt.Println("1. Lower rate limits increase total duration")
	fmt.Println("2. Higher rate limits may cause server-side throttling")
	fmt.Println("3. Optimal rate limit balances throughput and server protection")
	fmt.Println("4. Rate limiting prevents connection exhaustion")
	fmt.Println("\nRecommendations:")
	fmt.Println("- For production: Use 50-100 req/sec with session pooling")
	fmt.Println("- For testing: Start low (10-20 req/sec) and gradually increase")
	fmt.Println("- Monitor server response for throttling indicators")
	fmt.Println("- Adjust based on EPP server capacity and SLA")
}

// BenchmarkRateLimitLight tests light workload with different rate limits.
func BenchmarkRateLimitLight() {
	fmt.Println("\n=== Light Workload Rate Limit Test ===")
	fmt.Println("5 clients × 10 requests = 50 total requests")

	rateLimits := []float64{5, 10, 20, 50}

	for _, limit := range rateLimits {
		fmt.Printf("\n--- Rate Limit: %.0f req/sec ---\n", limit)
		_, _ = runRateLimitTest(limit, 5, 10)
		time.Sleep(1 * time.Second)
	}
}

// BenchmarkRateLimitHeavy tests heavy workload with different rate limits.
func BenchmarkRateLimitHeavy() {
	fmt.Println("\n=== Heavy Workload Rate Limit Test ===")
	fmt.Println("20 clients × 50 requests = 1000 total requests")

	rateLimits := []float64{50, 100, 200}

	for _, limit := range rateLimits {
		fmt.Printf("\n--- Rate Limit: %.0f req/sec ---\n", limit)
		_, _ = runRateLimitTest(limit, 20, 50)
		time.Sleep(2 * time.Second)
	}
}
