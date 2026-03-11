package main

import (
	"github.com/al0fayz/epp-pandi-client/examples"
)

func main() {
	examples.TestConnection()

	// ============================================================
	// Login Examples
	// ============================================================
	// examples.ExampleSecureLogin()
	// examples.ExampleLogin()
	// examples.ExampleInsecureLogin()

	// ============================================================
	// Contact Operations
	// ============================================================
	// examples.CheckContact()
	// examples.InfoContact()
	// examples.CreateContact()
	// examples.UpdateContact()
	// examples.DeleteContact()
	// examples.TransferContact()

	// ============================================================
	// Domain Operations
	// ============================================================
	// examples.CheckDomain()
	// examples.InfoDomain()
	// examples.InfoDomainDnssec()
	// examples.CreateDomain()
	// examples.CreateDomainDnssec()
	// examples.UpdateDomain()
	// examples.UpdateDomainDnssec()
	// examples.RenewDomain()
	// examples.DeleteDomain()
	// examples.TransferDomain()
	// examples.TransferDomainQuery()
	// examples.RestoreDomain()
	// examples.DeleteDomainByFile()

	// ============================================================
	// Host Operations
	// ============================================================
	// examples.CheckHost()
	// examples.InfoHost()
	// examples.CreateHost()
	// examples.UpdateHost()
	// examples.DeleteHost()

	// ============================================================
	// Poll Operations
	// ============================================================
	// examples.PollRequest()
	// examples.PollAck()

	// ============================================================
	// Load Testing & Benchmarks
	// ============================================================
	// Basic Load Tests
	// examples.BenchmarkCheckDomainLight()    // 5 clients × 10 req
	// examples.BenchmarkCheckDomainMedium()   // 10 clients × 20 req
	// examples.BenchmarkCheckDomainHeavy()    // 20 clients × 50 req
	// examples.BenchmarkInfoDomainMedium()    // Info operation test
	// examples.BenchmarkHelloHeavy()          // Hello operation test

	// Session Pool Load Tests
	// examples.BenchmarkPoolCheckDomainLight()   // Pool: 2-5 sessions, 10 workers
	// examples.BenchmarkPoolCheckDomainMedium()  // Pool: 3-10 sessions, 20 workers
	// examples.BenchmarkPoolCheckDomainHeavy()   // Pool: 5-20 sessions, 50 workers
	// examples.BenchmarkPoolInfoDomainMedium()   // Pool: Info operation
	// examples.BenchmarkPoolHelloHeavy()         // Pool: Hello operation

	// Rate Limiting Comparison
	// examples.CompareRateLimits()            // Compare 10, 50, 100, 200 req/sec
	// examples.BenchmarkRateLimitLight()      // Light workload rate limit test
	// examples.BenchmarkRateLimitHeavy()      // Heavy workload rate limit test
}
