# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go library implementing EPP (Extensible Provisioning Protocol) for PANDI (Indonesian Domain Registry). Implements RFC 5730–5734 and RFC 5910 (DNSSEC). This is a **client library only** — no server or HTTP layer.

## Commands

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./epp/... ./frames/... ./test/...

# Run a single test
go test -v ./epp/ -run TestDomainCheck

# Run benchmarks
go test -bench=. -benchmem ./epp/

# Build the example CLI
go build ./examples/cmd/epp-client/

# Run the example CLI
go run ./examples/cmd/epp-client/main.go

# Generate SSL certificates for local testing
bash ssl-generator.sh
```

Integration tests in `test/` require a live EPP server. Configure via `.env` (copy from `.env.example`):

```
EPP_HOST, EPP_PORT, EPP_USERNAME, EPP_PASSWORD, EPP_CERT_PATH, EPP_KEY_PATH, EPP_INSECURE_SKIP_VERIFY, EPP_DEBUG
```

## Architecture

### Package Layout

- **`epp/`** — Core client. `Client` struct handles TLS connection, authentication, session management, rate limiting, and all EPP command dispatch. Key files:
  - `conn.go` — TLS dial, `Connect()`, `Login()`, `Logout()`
  - `domain.go`, `contact.go`, `host.go`, `poll.go` — Command implementations
  - `pool.go` — `SessionPool` (min/max sessions, keep-alive)
  - `interfaces.go` — `FullEPPClient` composite interface (use this for mocking/DI)
  - `builder.go` — Fluent builder for domain creation
  - `ratelimit.go` — `golang.org/x/time/rate` integration
  - `keepalive.go`, `shutdown.go` — Lifecycle management

- **`frames/`** — XML data structures for every EPP command and response. Types map directly to EPP XML elements via struct tags. Extensions (DNSSEC, Launch, RGP, IIS/TMCH) each have their own file.

- **`examples/`** — Runnable usage examples and benchmark suites. `config.go` loads `.env` via `godotenv`. Not imported by `epp/` or `frames/`.

- **`test/`** — Integration tests against a real EPP server.

- **`xml/`** — Raw XML command/response templates for reference.

### Data Flow

```
Caller → frames.XxxType struct → Client.CommandName(ctx, &frame) → XML marshal → TLS write
                                                                    ← TLS read ← XML response bytes
```

All command methods return `([]byte, error)` — callers unmarshal the raw XML response using the `frames.ResponseXxx` types.

### Session Pool

`SessionPool` maintains a pool of authenticated `Client` connections. Use `pool.Get(ctx)` / `pool.Put(client)` for concurrent workloads instead of a single shared `Client`.

## RFC Commenting Standard (MANDATORY)

All public functions and types in `epp/` and `frames/` that implement EPP protocol behavior **must** include an RFC reference comment. See [AGENTS.md](AGENTS.md) for full standards. Required format:

```go
// CheckDomain implements the EPP <check> command for domain objects.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error)
```

RFC references are **not** required in `examples/`, test files, utility helpers, or builder/options code.

## PANDI-Specific Extensions

When implementing non-standard behavior required by PANDI, document it explicitly:

```go
// PANDI Extension: Supports additional contact type "billing" beyond RFC standard.
```

Extensions implemented: DNSSEC (`frames/dnssec.go`), Launch/TMCH (`frames/launch.go`), RGP (`frames/restore_domain.go`), IIS (`frames/iis.go`).

## Implementation Checklist

When adding new EPP functionality:
- [ ] Core function in `epp/` with RFC comment
- [ ] Frame type in `frames/` with RFC comment
- [ ] Unit test in `epp/*_test.go`
- [ ] Usage example in `examples/`
- [ ] Document any PANDI-specific deviation
