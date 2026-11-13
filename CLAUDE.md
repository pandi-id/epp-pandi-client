# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go library (`github.com/al0fayz/epp-pandi-client`, Go 1.26) implementing EPP (Extensible Provisioning Protocol). Built for PANDI, the Indonesian registry, but registry-neutral: login services are negotiated from the greeting and every extension is optional. Implements RFC 5730–5734, plus RFC 5910 (DNSSEC), RFC 3915 (RGP), RFC 8334 (launch phases), RFC 7848 (TMCH signed marks), RFC 8748 (fees), IDN (`idn-1.0`, Verisign `idnLang-1.0`) and IIS 1.2. This is a **client library only** — no server or HTTP layer.

## Commands

```bash
# Unit tests (offline, no server needed)
go test ./epp/ ./test/

# Run a single test
go test -v ./epp/ -run TestNewClient
go test -v ./test/ -run TestDomainCheck

# Benchmarks
go test -bench=. -benchmem ./epp/

# Build everything (library + examples)
go build ./...
go vet ./...

# One command per run inside a full session (login → command → logout); needs .env + client certs
go run ./examples/cmd/eppctl check-domain example.id
go run ./examples/cmd/eppctl multi-session -sessions 2 -workers 4 a.id b.id c.id
EPP_DEBUG=true go run ./examples/cmd/eppctl hello   # prints greeting + every request/response XML

# Older menu-style example runner (uncomment calls in main.go)
go run ./examples/cmd/epp-client/main.go

# Generate self-signed certs into ssl-certs/ for local testing
bash ssl-generator.sh
```

**No test in this repo talks to a live server.** `test/epp_test.go` is a consolidated encode/decode suite for `frames/` types (the `frames/` package itself has no `_test.go` files). `epp/golden_test.go` parses the XML fixtures in `test/testdata/golden/`, located via a path relative to the `epp/` package dir. Live-server interaction happens only through `examples/`.

`TODO.md` tracks the 2026-11-13 audit: what was fixed (P0 encoding bugs, pool bugs, RFC compliance items) and what remains (`Client` field encapsulation, XML-DSig verification of SMDs, semver tag). `CHANGELOG.md` lists the breaking API changes. CI (`.github/workflows/ci.yml`) runs gofmt, `go mod tidy -diff`, vet, and `go test -race ./...`; `make ci` does the same locally.

`epp/testserver_test.go` is an in-process TLS fake EPP server; use `newFakeEPPServer(t)` and `srv.clientOpts()` to test anything that needs a real connection (sessions, pool, keep-alive) without network access.

The example CLI reads `.env` (copy from `.env.example`) via `examples/config.go`: `EPP_HOST, EPP_PORT, EPP_USERNAME, EPP_PASSWORD, EPP_CERT_PATH, EPP_KEY_PATH, EPP_INSECURE_SKIP_VERIFY, EPP_DEBUG`. `cmd/eppctl` runs one command per invocation inside a full session; `cmd/epp-client/main.go` is a menu of commented-out example calls wrapped in `WithSession`. `ssl-certs/` and `.env` are gitignored.

## Architecture

### Packages

- **`epp/`** — `Client` (TLS conn, auth, retry, rate limit, txn IDs, zap logger) and all command methods. `interfaces.go` defines `FullEPPClient` (use for mocks/DI). `pool.go` has `SessionPool` (`Acquire`/`Release`, min/max sessions, keep-alive). `builder.go` is a fluent domain-create builder. `options.go` has the `WithXxx` functional options for `NewClient`.
- **`frames/`** — XML structs for every command and response, one file per command family; extensions each have their own file (`dnssec.go`, `launch.go`, `mark.go`, `fee.go`, `idn.go`, `restore_domain.go`, `iis.go`). `mark.go` also has `ParseSMD` for TMCH `.smd` files.
- **`examples/`** — one function per RFC feature (`func X(client *epp.Client) error`, decoding via `epp.Decode`), plus load-test benchmarks. Not imported by `epp/` or `frames/`. `session.go` has `WithSession` (login → fn → logout), `multi_session.go` shows `SessionPool` usage, `cmd/eppctl/` is the per-command CLI, and `cmd/epp-client/` is the menu runner.
- **`test/`** — offline encode/decode tests and `testdata/golden/` XML fixtures.
- **`xml/`** — raw XML request/response templates for reference only.
- **`docs/`** — user docs, written in Indonesian.

### Request path (the part that spans files)

```
frames.XxxType → Client.CheckDomain(ctx, &frame)      (domain.go / contact.go / host.go / poll.go)
              → c.sendCommand(ctx, frame, "domain")    (command.go: nil check, clTRID from TxnIDGenerator)
              → EncodeWithTxnID(frame, ClientXMLAttributes(), txnID)   (utils.go)
                   xml.Marshal → xmltree.Parse → addNameSpaceAlias → inject <clTRID> → wrap in <epp xmlns=...>
              → c.Send(ctx, bytes)                     (conn.go: rate-limit wait, 4-byte length-prefixed write/read)
              ← raw []byte response
```

Every command method returns `([]byte, error)`. Decode with `epp.Decode[frames.XxxDataType](raw, ext)` (returns response, typed data, and a `*frames.Error` for 2xxx results) or `epp.DecodeResponse(raw)` for commands without `<resData>`. The manual form is `frames.Response{ResultData: &frames.XxxDataType{}}` then `xml.Unmarshal`.

### Non-obvious mechanics

- **Struct-tag namespace convention.** Command frames put the namespace *and* the element path in one tag, e.g. `xml:"urn:ietf:params:xml:ns:domain-1.0 command>check>check"`. Child fields use bare tag names. The namespace in the tag is what `addNameSpaceAlias` uses to add the `domain:` / `contact:` / `secDNS:` prefix.
- **Adding a new extension namespace requires registering its alias** in the package-level `namespaceAliases` map (`epp/utils.go`); otherwise `Encode` returns `ErrUnknownNamespace`. Also add the URI to `DefaultExtensionURIs` (`epp/conn.go`) so it is requested at login when the server advertises it. The encoder is stdlib only: marshal → token tree → prefix rewrite → indent; redundant default `xmlns` is dropped.
- **Extensions attach via `ExtensionBlock`.** Check/Info/Create/Update/Renew/Transfer/Restore frames have an `Extension *ExtensionBlock` field; call `SetExtension(payload)` or typed helpers (`AddDnssec`, `ChangeDnssec`, `AddExtension`). A payload is either a wrapper struct whose field carries the namespaced tag (DNSSEC, launch, RGP) or a type with its own `MarshalXML` that writes a namespaced root (fee). Use `frames.Extensions{a, b}` to send several in one block. `frames.FeeNamespace` picks fee-1.0 or fee-0.21.
- **Optional child elements are pointers** (`*Period`, `*NameServer`, `*E164Type`, `*AuthInfo`, `*DNSSECRemove`…) because `encoding/xml` never omits a struct value and an empty `<domain:ns/>` is schema-invalid. Prefer the setters (`SetPeriod`, `AddHostObj`, `AddVoice`…) over struct literals. Frames may implement `Validate() error`; `sendCommand` calls it before encoding (`epp.Validator`).
- **`Connect` needs a client certificate** (`TLSConfig.Certificates` or `GetClientCertificate`). TLS 1.2 is the floor and a caller's `MinVersion` is honoured. `ConnectContext` takes a context; `WithTimeouts` sets dial/greeting/read/write deadlines. The greeting is parsed into `Client.Greeting()` and default login services are intersected with the server `<svcMenu>` (`WithLoginServices` sends an explicit list verbatim).
- **clTRID is on by default** (prefix `EPP`); `WithoutTransactionID()` disables it. `Send` is mutex-serialized (RFC 5734 §4), closes the connection on any transport error and after a 1500/2500/2501/2502 result, so reconnect or use `SessionPool` after a failure. `SessionPool.Do(ctx, fn)` retries `fn` once on a fresh session when the previous one was lost; only use it for idempotent work.
- **Debug logging** (`WithDebug(true)` / `EPP_DEBUG=true`) pretty-prints every request and response; `<pw>` and `<newPW>` are redacted.

## RFC Commenting Standard (MANDATORY)

All public functions and types in `epp/` and `frames/` that implement EPP protocol behavior **must** include an RFC reference comment. See [AGENTS.md](AGENTS.md) for the full standard. Required format:

```go
// CheckDomain implements the EPP <check> command for domain objects.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error)
```

RFC references are **not** required in `examples/`, test files, utility helpers, or builder/options code.

## PANDI-Specific Extensions

When implementing non-standard behavior required by PANDI, document it explicitly:

```go
// PANDI Policy: a "billing" contact is REQUIRED for .id domains (the "billing" type itself is standard RFC 5731).
```

## Implementation Checklist

When adding new EPP functionality:
- [ ] Core function in `epp/` with RFC comment
- [ ] Frame type in `frames/` with RFC comment, pointers for optional children, `Validate()` for structural rules (and namespace alias registered if new)
- [ ] Encode test in the style of `epp/encode_extension_test.go` and/or decode test in `test/epp_test.go`; use the fake server for connection-level behaviour
- [ ] Usage example in `examples/` and a commented entry in `examples/cmd/epp-client/main.go`
- [ ] Document any PANDI-specific deviation
