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

type BenchmarkResult struct {
	TotalRequests     int64
	SuccessRequests   int64
	FailedRequests    int64
	TotalDuration     time.Duration
	MinLatency        time.Duration
	MaxLatency        time.Duration
	AvgLatency        time.Duration
	RequestsPerSec    float64
	ConcurrentClients int
}

type BenchmarkConfig struct {
	ConcurrentClients int
	RequestsPerClient int
	RateLimit         float64
	Operation         string
	Domain            string
	Timeout           time.Duration
}

func RunLoadTest(config BenchmarkConfig) (*BenchmarkResult, error) {
	fmt.Printf("\n=== EPP Load Test Configuration ===\n")
	fmt.Printf("Concurrent Clients: %d\n", config.ConcurrentClients)
	fmt.Printf("Requests per Client: %d\n", config.RequestsPerClient)
	fmt.Printf("Rate Limit: %.2f req/sec\n", config.RateLimit)
	fmt.Printf("Operation: %s\n", config.Operation)
	fmt.Printf("Timeout: %v\n", config.Timeout)
	fmt.Printf("\nStarting load test...\n\n")

	result := &BenchmarkResult{
		ConcurrentClients: config.ConcurrentClients,
		MinLatency:        time.Hour,
	}

	var wg sync.WaitGroup
	var totalLatency int64
	var latencyMutex sync.Mutex

	startTime := time.Now()

	for i := 0; i < config.ConcurrentClients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()

			client, err := epp.NewClient(
				epp.WithStaticCertificate(CERTPATH, KEYPATH),
				epp.WithInsecureSkipVerify(INSECURE_SKIP_VERIFY),
				epp.WithRateLimit(config.RateLimit, 1),
				epp.WithTransactionID(fmt.Sprintf("LOAD-%d", clientID)),
			)
			if err != nil {
				log.Printf("Client %d: Failed to create client: %v", clientID, err)
				return
			}

			addr := fmt.Sprintf("%s:%s", HOST, PORT)
			_, err = client.Connect(addr)
			if err != nil {
				log.Printf("Client %d: Failed to connect: %v", clientID, err)
				return
			}
			defer func() { _ = client.Close() }()

			ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
			defer cancel()

			_, err = client.Login(ctx, USERNAME, PASSWORD)
			if err != nil {
				log.Printf("Client %d: Failed to login: %v", clientID, err)
				return
			}

			for j := 0; j < config.RequestsPerClient; j++ {
				reqStart := time.Now()

				err := performOperation(ctx, client, config.Operation, config.Domain)

				reqLatency := time.Since(reqStart)

				atomic.AddInt64(&result.TotalRequests, 1)

				if err != nil {
					atomic.AddInt64(&result.FailedRequests, 1)
					log.Printf("Client %d Request %d: Failed - %v", clientID, j+1, err)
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

				if (j+1)%10 == 0 {
					fmt.Printf("Client %d: Completed %d/%d requests\n", clientID, j+1, config.RequestsPerClient)
				}
			}

			_, _ = client.Logout(ctx)
		}(i)
	}

	wg.Wait()

	result.TotalDuration = time.Since(startTime)

	if result.SuccessRequests > 0 {
		result.AvgLatency = time.Duration(totalLatency / result.SuccessRequests)
	}

	result.RequestsPerSec = float64(result.TotalRequests) / result.TotalDuration.Seconds()

	printBenchmarkResults(result)

	return result, nil
}

func performOperation(ctx context.Context, client *epp.Client, operation, domain string) error {
	switch operation {
	case "check":
		return performCheckDomain(ctx, client, domain)
	case "info":
		return performInfoDomain(ctx, client, domain)
	case "hello":
		return performHello(ctx, client)
	default:
		return fmt.Errorf("unknown operation: %s", operation)
	}
}

func performCheckDomain(ctx context.Context, client *epp.Client, domain string) error {
	domainCheck := &frames.DomainCheckType{
		Check: frames.DomainCheck{
			Names: []string{domain},
		},
	}

	_, err := client.CheckDomain(ctx, domainCheck)
	return err
}

func performInfoDomain(ctx context.Context, client *epp.Client, domain string) error {
	domainInfo := &frames.DomainInfoType{
		Info: frames.DomainInfo{
			Name: frames.DomainInfoName{
				Name:  domain,
				Hosts: frames.DomainHostsAll,
			},
		},
	}

	_, err := client.InfoDomain(ctx, domainInfo)
	return err
}

func performHello(ctx context.Context, client *epp.Client) error {
	_, err := client.Hello(ctx)
	return err
}

func printBenchmarkResults(result *BenchmarkResult) {
	fmt.Printf("\n=== Load Test Results ===\n")
	fmt.Printf("Total Requests:      %d\n", result.TotalRequests)
	fmt.Printf("Successful:          %d (%.2f%%)\n", result.SuccessRequests, float64(result.SuccessRequests)/float64(result.TotalRequests)*100)
	fmt.Printf("Failed:              %d (%.2f%%)\n", result.FailedRequests, float64(result.FailedRequests)/float64(result.TotalRequests)*100)
	fmt.Printf("\nPerformance Metrics:\n")
	fmt.Printf("Total Duration:      %v\n", result.TotalDuration)
	fmt.Printf("Requests/sec:        %.2f\n", result.RequestsPerSec)
	fmt.Printf("Min Latency:         %v\n", result.MinLatency)
	fmt.Printf("Max Latency:         %v\n", result.MaxLatency)
	fmt.Printf("Avg Latency:         %v\n", result.AvgLatency)
	fmt.Printf("Concurrent Clients:  %d\n", result.ConcurrentClients)
	fmt.Printf("\n=== End of Results ===\n")
}

func BenchmarkCheckDomainLight() {
	config := BenchmarkConfig{
		ConcurrentClients: 5,
		RequestsPerClient: 10,
		RateLimit:         10.0,
		Operation:         "check",
		Domain:            "example.id",
		Timeout:           30 * time.Second,
	}

	_, _ = RunLoadTest(config)
}

func BenchmarkCheckDomainMedium() {
	config := BenchmarkConfig{
		ConcurrentClients: 10,
		RequestsPerClient: 20,
		RateLimit:         20.0,
		Operation:         "check",
		Domain:            "example.id",
		Timeout:           30 * time.Second,
	}

	_, _ = RunLoadTest(config)
}

func BenchmarkCheckDomainHeavy() {
	config := BenchmarkConfig{
		ConcurrentClients: 20,
		RequestsPerClient: 50,
		RateLimit:         50.0,
		Operation:         "check",
		Domain:            "example.id",
		Timeout:           60 * time.Second,
	}

	_, _ = RunLoadTest(config)
}

func BenchmarkInfoDomainLight() {
	config := BenchmarkConfig{
		ConcurrentClients: 5,
		RequestsPerClient: 10,
		RateLimit:         10.0,
		Operation:         "info",
		Domain:            "example.id",
		Timeout:           30 * time.Second,
	}

	_, _ = RunLoadTest(config)
}

func BenchmarkHelloLight() {
	config := BenchmarkConfig{
		ConcurrentClients: 5,
		RequestsPerClient: 20,
		RateLimit:         20.0,
		Operation:         "hello",
		Domain:            "",
		Timeout:           30 * time.Second,
	}

	_, _ = RunLoadTest(config)
}
