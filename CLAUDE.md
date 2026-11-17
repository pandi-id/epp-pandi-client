# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go library (`github.com/teknispandi/epp-pandi-client/v2`, Go 1.26) implementing EPP (Extensible Provisioning Protocol). Built for PANDI, the Indonesian registry, but registry-neutral: login services are negotiated from the greeting and every extension is optional. Implements RFC 5730–5734, plus RFC 5910 (DNSSEC), RFC 3915 (RGP), RFC 8334 (launch phases), RFC 7848 (TMCH signed marks), RFC 8748 (fees), IDN (`idn-1.0`, Verisign `idnLang-1.0`) and IIS 1.2. This is a **client library only** — no server or HTTP layer. `README.md` is the only user documentation; keep it current when public API changes.

## Commands

```bash
make test              # go test ./...  (offline; uses an in-process fake EPP server)
make ci                # vet + race tests + gofmt check + tidy check + build examples — run before tagging
go test -v ./epp/ -run TestSessionPool          # one test
go test -v ./test/ -run TestDomainCheck
go test -bench=. -benchmem ./epp/

# Live-server usage (needs .env from .env.example and client certs)
go run ./examples/cmd/eppctl check-domain example.id
EPP_DEBUG=true go run ./examples/cmd/eppctl hello   # prints greeting + every request/response XML
go run ./examples/cmd/epp-client/main.go            # menu runner: uncomment calls in main.go
bash ssl-generator.sh                               # self-signed certs into ssl-certs/ for local testing
```

**Schema validation:** `epp/xsd_test.go` validates every encodable frame and every `xml/` template against the IANA XSDs in `test/testdata/xsd/` using `xmllint` (skipped when absent). Add a case to `TestFramesValidateAgainstXSD` for every new frame or extension; it is the fastest way to catch empty elements, wrong nesting or wrong order.

**No test talks to a live server.** `epp/testserver_test.go` is an in-process TLS fake EPP server; use `newFakeEPPServer(t)` and `srv.clientOpts()` for anything that needs a real connection (sessions, pool, keep-alive). `test/epp_test.go` is the encode/decode suite for `frames/`; `epp/golden_test.go` parses fixtures in `test/testdata/golden/` via a path relative to `epp/`.

`ssl-certs/` (except `.gitkeep`) and `.env` are gitignored and must stay so. There is no CI workflow in the repo by the owner's choice; `make ci` is the pre-release gate.

## Architecture

### Packages

- **`epp/`** — `Client` (TLS conn, auth, retry, rate limit, txn IDs, zap logger) and all command methods. `interfaces.go` defines `FullEPPClient` (use for mocks/DI). `pool.go` has `SessionPool` (`Acquire`/`Release`/`Do`). `builder.go` is a fluent domain-create builder. `options.go` has the `WithXxx` options for `NewClient`. `decode.go` has the generic `Decode[T]`.
- **`frames/`** — XML structs for every command and response, one file per command family; extensions each have their own file (`dnssec.go`, `launch.go`, `mark.go`, `fee.go`, `idn.go`, `restore_domain.go`, `iis.go`). `mark.go` also has `ParseSMD` for TMCH `.smd` files. `result.go` has result codes, `frames.Error` and `Response` helpers.
- **`examples/`** — one function per RFC feature (`func X(client *epp.Client) error`, decoding via `epp.Decode`), plus load-test benchmarks. Not imported by `epp/` or `frames/`. `session.go` has `WithSession` (login → fn → logout), `multi_session.go` shows `SessionPool`, `cmd/eppctl/` is the per-command CLI, `cmd/epp-client/` the menu runner.
- **`test/`** — offline encode/decode tests and `testdata/golden/` XML fixtures.
- **`xml/`** — raw XML request/response templates for reference only.

### Request path (the part that spans files)

```
frames.XxxType → Client.CheckDomain(ctx, &frame)      (domain.go / contact.go / host.go / poll.go)
              → c.sendCommand(ctx, frame, "domain check")  (command.go: nil check, Validate(), clTRID)
              → EncodeWithTxnID(frame, ClientXMLAttributes(), txnID)   (utils.go)
                   xml.Marshal → token tree → prefix rewrite (namespaceAliases) → inject <clTRID> → <epp xmlns=...>
              → c.Send(ctx, bytes)                     (conn.go: rate-limit wait, mutex, 4-byte length-prefixed write/read)
              ← raw []byte response
```

Every command method returns `([]byte, error)`. Decode with `epp.Decode[frames.XxxDataType](raw, ext)` (returns response, typed data, and a `*frames.Error` for 2xxx results) or `epp.DecodeResponse(raw)` for commands without `<resData>`.

### Non-obvious mechanics

- **Struct-tag namespace convention.** Command frames put the namespace *and* the element path in one tag, e.g. `xml:"urn:ietf:params:xml:ns:domain-1.0 command>check>check"`. Child fields use bare tag names. The namespace in the tag is what the encoder turns into the `domain:` / `secDNS:` prefix.
- **Adding a new extension namespace requires registering its alias** in the package-level `namespaceAliases` map (`epp/utils.go`); otherwise `Encode` returns `ErrUnknownNamespace`. Also add the URI to `DefaultExtensionURIs` (`epp/conn.go`) so it is requested at login when the server advertises it. The encoder is stdlib only; redundant default `xmlns` is dropped and nested namespaces get their own declaration.
- **Extensions attach via `ExtensionBlock`.** Check/Info/Create/Update/Delete/Renew/Transfer/Restore frames have an `Extension *ExtensionBlock` field; call `SetExtension(payload)` or typed helpers (`AddDnssec`, `ChangeDnssec`, `AddExtension`). A payload is either a wrapper struct whose field carries the namespaced tag (DNSSEC, launch, RGP, IDN) or a type with its own `MarshalXML` that writes a namespaced root (fee). Use `frames.Extensions{a, b}` to send several in one block. `frames.FeeNamespace` picks fee-1.0 or fee-0.21.
- **Optional child elements are pointers** (`*Period`, `*NameServer`, `*E164Type`, `*AuthInfo`, `*DNSSECRemove`…) because `encoding/xml` never omits a struct value and an empty `<domain:ns/>` is schema-invalid. Prefer the setters over struct literals. Frames may implement `Validate() error`; `sendCommand` calls it before encoding (`epp.Validator`). `epp/encode_extension_test.go` guards the wire format.
- **`Connect` needs a client certificate** (`TLSConfig.Certificates` or `GetClientCertificate`). TLS 1.2 is the floor and a caller's `MinVersion` is honoured. `ConnectContext` takes a context; `WithTimeouts` sets dial/greeting/read/write deadlines. The greeting is parsed into `Client.Greeting()` and default login services are intersected with the server `<svcMenu>` (`WithLoginServices` sends an explicit list verbatim).
- **clTRID is on by default** (prefix `EPP`); `WithoutTransactionID()` disables it. `Send` is mutex-serialized (RFC 5734 §4), closes the connection on any transport error and after a 1500/2500/2501/2502 result, so reconnect or use `SessionPool` after a failure. `SessionPool.Do(ctx, fn)` retries `fn` once on a fresh session when the previous one was lost; only use it for idempotent work.
- **Debug logging** (`WithDebug(true)` / `EPP_DEBUG=true`) pretty-prints the greeting and every request/response; `redactCredentials` (`epp/conn.go`) masks `<pw>`, `<newPW>` and every authInfo `*:pw` in requests and responses. Frames are formatted only when the logger has Debug enabled.
- **SMD signatures are not verified** (`frames.SignedMark.Signature` is kept verbatim); the registry verifies them.

## RFC Commenting Standard (MANDATORY)

Every public function and type in `epp/` and `frames/` that implements EPP protocol behavior must carry an RFC reference comment in this form:

```go
// CheckDomain implements the EPP <check> command for domain objects.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error)
```

Rules: link the exact section; keep existing references intact when refactoring; for extensions without an RFC (idn-1.0, idnLang, fee-0.21) link the draft or vendor document. RFC references are **not** required in `examples/`, test files, utility helpers, or builder/options code.

Document registry policy that goes beyond the RFC explicitly, and distinguish it from the standard:

```go
// PANDI Policy: a "billing" contact is REQUIRED for .id domains (the "billing" type itself is standard RFC 5731).
```

## Releasing

Breaking changes to `frames/` or `epp/` require a major bump and a new module path (`/v3`…). Otherwise: update `CHANGELOG.md`, run `make ci`, tag `vX.Y.Z`, push the tag. Never commit `.env` or anything under `ssl-certs/`.

## Implementation Checklist

When adding new EPP functionality:
- [ ] Core function in `epp/` with RFC comment
- [ ] Frame type in `frames/` with RFC comment, pointers for optional children, `Validate()` for structural rules (and namespace alias registered if new)
- [ ] Encode test in the style of `epp/encode_extension_test.go` and/or decode test in `test/epp_test.go`; use the fake server for connection-level behaviour
- [ ] Usage example in `examples/` and a commented entry in `examples/cmd/epp-client/main.go`
- [ ] README section and CHANGELOG entry
