// epp-client is a menu-style runner: open one session, then uncomment the
// examples you want to run. For one command per run see ../eppctl.
package main

import (
	"context"
	"log"

	"github.com/al0fayz/epp-pandi-client/v2/epp"
	"github.com/al0fayz/epp-pandi-client/v2/examples"
)

func main() {
	err := examples.WithSession(func(ctx context.Context, client *epp.Client) error {
		log.Printf("connected to %s", client.Greeting().ServerID)

		// ── Domain Operations (RFC 5731) ─────────────────────────────────────
		// must(examples.CheckDomain(client))           // §3.1.1 — availability check
		// must(examples.InfoDomain(client))            // §3.1.2 — domain info
		// must(examples.CreateDomain(client))          // §3.2.1 — register domain
		// must(examples.CreateDomainWithDNSSEC(client))// §3.2.1 + RFC 5910 — register with DS records
		// must(examples.UpdateDomain(client))          // §3.2.5 — add/remove NS, contacts, status
		// must(examples.UpdateDomainDNSSEC(client))    // §3.2.5 + RFC 5910 — update DS records
		// must(examples.DeleteDomain(client))          // §3.2.2 — delete domain
		// must(examples.RenewDomain(client))           // §3.2.3 — extend registration period

		// ── Domain Transfer (RFC 5731 §3.2.4) ───────────────────────────────
		// must(examples.TransferDomainRequest(client)) // initiate inbound transfer
		// must(examples.TransferDomainQuery(client))   // query transfer status
		// must(examples.TransferDomainApprove(client)) // approve pending transfer (losing registrar)
		// must(examples.TransferDomainReject(client))  // reject pending transfer (losing registrar)
		// must(examples.TransferDomainCancel(client))  // cancel pending transfer (gaining registrar)

		// ── Domain Restore (RFC 3915) ────────────────────────────────────────
		// must(examples.RestoreDomain(client))         // §3.1 — step 1: restore request
		// must(examples.RestoreReportDomain(client))   // §3.2 — step 2: restore report

		// ── DNSSEC Info (RFC 5910) ───────────────────────────────────────────
		// must(examples.InfoDomainDNSSEC(client))      // §5.1 — info with DNSSEC extension

		// ── Launch Phase / TMCH (RFC 8334, RFC 7848) ─────────────────────────
		// must(examples.LaunchCheckDomain(client))         // §3.1 — claims check
		// must(examples.CreateDomainLaunchSunrise(client)) // §3.3.1 — sunrise create (EPP_SMD_FILE=path.smd)
		// must(examples.CreateDomainLaunchClaims(client))  // §3.3.2 — claims create with notice
		// must(examples.InspectSMD(os.Getenv("EPP_SMD_FILE"))) // parse a TMCH .smd file (no session needed)

		// ── IDN ──────────────────────────────────────────────────────────────
		// must(examples.CreateDomainIDN(client))        // idn-1.0 or idnLang-1.0, chosen from greeting
		// must(examples.InfoDomainIDN(client))          // read the recorded IDN table

		// ── Fee (RFC 8748) ───────────────────────────────────────────────────
		// must(examples.FeeCheckDomain(client))        // §5.1.1 — quote create fee
		// must(examples.CreateDomainWithFee(client))   // §5.2.1 — create with fee ack
		// must(examples.RestoreDomainWithFee(client))  // §5.2.5 + RFC 3915 — restore with fee
		// must(examples.LaunchInfoDomain(client))      // RFC 8334 §3.2 — sunrise application status

		// ── Poll (RFC 5730 §2.9.2.3) ────────────────────────────────────────
		// must(examples.PollRequest(client))           // dequeue next message
		// must(examples.PollAck(client, "1548"))       // acknowledge message by ID

		// ── Session ──────────────────────────────────────────────────────────
		// must(examples.Greeting(client))              // <hello> — re-fetch server greeting

		// ── Contact (RFC 5733) ───────────────────────────────────────────────
		// must(examples.CheckContact(client))
		// must(examples.CreateContact(client))
		// must(examples.InfoContact(client))
		// must(examples.UpdateContact(client))
		// must(examples.DeleteContact(client))
		// must(examples.TransferContact(client))

		// ── Host (RFC 5732) ──────────────────────────────────────────────────
		// must(examples.CheckHost(client))
		// must(examples.CreateHost(client))
		// must(examples.InfoHost(client))
		// must(examples.UpdateHost(client))
		// must(examples.DeleteHost(client))

		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// ── Multi-session / benchmarks (open their own sessions) ─────────────────
	// must(examples.ExampleLogin())
	// _, err = examples.MultiSession([]string{"a.id", "b.id", "c.id"}, 2, 4); must(err)
	// examples.BenchmarkCheckDomainLight()
	// examples.BenchmarkPoolCheckDomainMedium()
	// examples.CompareRateLimits()
}

// must aborts the run on the first failing example.
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
