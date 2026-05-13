package main

import (
	"context"
	"log"

	"github.com/al0fayz/epp-pandi-client/examples"
)

func main() {
	client, err := examples.Login()
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer func() {
		client.Logout(context.Background())
		client.Close()
	}()

	// ── Domain Operations (RFC 5731) ─────────────────────────────────────────

	// examples.CheckDomain(client)           // §3.1.1 — availability check
	// examples.InfoDomain(client)            // §3.1.2 — domain info
	// examples.CreateDomain(client)          // §3.2.1 — register domain
	// examples.CreateDomainWithDNSSEC(client)// §3.2.1 + RFC 5910 — register with DS records
	// examples.UpdateDomain(client)          // §3.2.5 — add/remove NS, contacts, status
	// examples.UpdateDomainDNSSEC(client)    // §3.2.5 + RFC 5910 — update DS records
	// examples.DeleteDomain(client)          // §3.2.2 — delete domain
	// examples.RenewDomain(client)           // §3.2.3 — extend registration period

	// ── Domain Transfer (RFC 5731 §3.2.4) ───────────────────────────────────

	// examples.TransferDomainRequest(client) // initiate inbound transfer
	// examples.TransferDomainQuery(client)   // query transfer status
	// examples.TransferDomainApprove(client) // approve pending transfer (losing registrar)
	// examples.TransferDomainReject(client)  // reject pending transfer (losing registrar)
	// examples.TransferDomainCancel(client)  // cancel pending transfer (gaining registrar)

	// ── Domain Restore (RFC 3915) ────────────────────────────────────────────

	// examples.RestoreDomain(client)         // §3.1 — step 1: restore request
	// examples.RestoreReportDomain(client)   // §3.2 — step 2: restore report

	// ── DNSSEC Info (RFC 5910) ───────────────────────────────────────────────

	// examples.InfoDomainDNSSEC(client)      // §5.1 — info with DNSSEC extension

	// ── Launch Phase (RFC 8334) ──────────────────────────────────────────────

	// examples.LaunchCheckDomain(client)           // §3.1 — claims check
	// examples.CreateDomainLaunchSunrise(client)   // §3.3 — sunrise create with SMD
	// examples.CreateDomainLaunchClaims(client)    // §3.3 — claims create with notice

	// ── Poll (RFC 5730 §2.9.2.3) ────────────────────────────────────────────

	// examples.PollRequest(client)           // dequeue next message
	// examples.PollAck(client, "1548")       // acknowledge message by ID

	// ── Session ──────────────────────────────────────────────────────────────

	// examples.Greeting(client)              // <hello> — re-fetch server greeting
	// examples.ExampleLogin()                // full connect → login → logout demo

	// ── Contact / Host Operations ────────────────────────────────────────────

	// examples.CheckContact()
	// examples.CreateContact()
	// examples.InfoContact()
	// examples.UpdateContact()
	// examples.DeleteContact()
	// examples.TransferContact()
	// examples.CheckHost()
	// examples.CreateHost()
	// examples.InfoHost()
	// examples.UpdateHost()
	// examples.DeleteHost()

	// ── Benchmarks ───────────────────────────────────────────────────────────

	// examples.BenchmarkCheckDomainLight()
	// examples.BenchmarkCheckDomainMedium()
	// examples.BenchmarkCheckDomainHeavy()
	// examples.BenchmarkPoolCheckDomainMedium()
	// examples.CompareRateLimits()
}
