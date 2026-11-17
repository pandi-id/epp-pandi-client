# epp-pandi-client

A Go client library for EPP, the Extensible Provisioning Protocol used to
provision domain names, hosts and contacts at domain registries.

It was built for PANDI (Pengelola Nama Domain Internet Indonesia) and is
registry-neutral: the services requested at login are negotiated from the
server greeting and every extension is optional, so it works against gTLD
and other ccTLD registries as well. It is a client library only, with no
server or HTTP layer.

| Specification | Coverage |
|---|---|
| RFC 5730 / 5734 | Core protocol, greeting, login, logout, hello, poll, TCP framing |
| RFC 5731 / 5732 / 5733 | Domain, host and contact check, info, create, update, delete, renew, transfer |
| RFC 5910 | DNSSEC (dsData and keyData, create, update, info) |
| RFC 3915 | Registry Grace Period: restore request and restore report |
| RFC 8334 | Launch phases: claims check, sunrise and claims create, info, delete, update |
| RFC 7848 | TMCH signed marks: `mark-1.0`, `signedMark-1.0`, `.smd` file parsing |
| RFC 8748 | Fee extension (`fee-1.0`, with the `fee-0.21` draft also supported) |
| IDN | `idn-1.0` (draft-ietf-eppext-idnmap) and Verisign `idnLang-1.0` |
| IIS 1.2 | `.se`-style organisation and VAT number extension |

## Installation

```bash
go get github.com/teknispandi/epp-pandi-client/v2
```

Requires Go 1.23 or newer. The module path carries `/v2` because the 2.0.0
release changed the public API of the `frames` package; see
[CHANGELOG.md](CHANGELOG.md) for migration notes.

## Quick start

```go
package main

import (
    "context"
    "log"

    "github.com/teknispandi/epp-pandi-client/v2/epp"
    "github.com/teknispandi/epp-pandi-client/v2/frames"
)

func main() {
    client, err := epp.NewClient(
        epp.WithStaticCertificate("client.crt", "client.key"),
        epp.WithDebug(false),
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    if _, err := client.ConnectContext(ctx, "epp.example.net:700"); err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    if _, err := client.Login(ctx, "registrar-id", "password"); err != nil {
        log.Fatal(err)
    }
    defer client.Logout(ctx)

    check := &frames.DomainCheckType{}
    check.SetMultiDomain([]string{"example.id", "example.com"})

    raw, err := client.CheckDomain(ctx, check)
    if err != nil {
        log.Fatal(err)
    }
    resp, data, err := epp.Decode[frames.DomainCheckDataType](raw, nil)
    if err != nil {
        log.Fatal(err) // *frames.Error for 2xxx results
    }
    log.Printf("%d %s", resp.Code(), resp.Message())
    for _, cd := range data.CheckData.CheckDomain {
        log.Printf("%s available=%v %s", cd.Name.Value, cd.Name.Available, cd.Reason)
    }
}
```

Every command method returns the raw XML response as `[]byte`. Decode it
with `epp.Decode[T](raw, ext)`, which fills `<resData>` into `T`, optionally
fills `<extension>` into `ext`, and returns a `*frames.Error` when the result
code is 2xxx. Use `epp.DecodeResponse(raw)` for commands without `<resData>`
such as update, delete and logout.

## Configuration

`epp.NewClient` takes functional options:

| Option | Purpose |
|---|---|
| `WithStaticCertificate(cert, key)` | Load the client certificate once (mutual TLS is mandatory, RFC 5734 §9) |
| `WithCertificateLoader(cert, key)` | Load the certificate on each handshake so it can be rotated without restart |
| `WithTLSConfig(*tls.Config)` | Full control; `MinVersion` is honoured, otherwise TLS 1.2 is the floor |
| `WithInsecureSkipVerify(true)` | Skip server certificate verification. Development only |
| `WithTimeouts(epp.Timeouts{...})` | Dial, greeting, read and write deadlines (defaults 10 s, 30 s, 30 s, 10 s) |
| `WithRateLimit(rps, burst)` | Token-bucket rate limit on outgoing commands |
| `WithRetry(max, delay)` | Exponential backoff with jitter for `SendWithRetry` on temporary network errors |
| `WithTransactionID(prefix)` | Prefix for the automatic `clTRID`; a generator with prefix `EPP` is installed by default |
| `WithoutTransactionID()` | Send commands without `clTRID` (allowed by RFC 5730, rejected by most registries) |
| `WithLoginServices(objURIs, extURIs)` | Exact service lists for `<login>`; by default the built-in lists are filtered against the greeting |
| `WithLoginLanguage(tag)` / `WithLoginVersion(v)` | `<lang>` and `<version>` in `<login>` (defaults `en`, `1.0`) |
| `WithDebug(true)` | Development logger that prints the greeting and every request and response as XML, passwords and authInfo redacted |
| `WithLogger(*zap.Logger)` | Your own structured logger |

### Certificates

EPP uses mutual TLS. The registry issues a client certificate against your
CSR; place the certificate (with any intermediate, but not the root) and the
private key where `WithStaticCertificate` can read them. For local testing
against your own server, `bash ssl-generator.sh` writes a self-signed pair
into `ssl-certs/`, which is gitignored.

Registries commonly use private CAs. If the server certificate is not in your
trust store you can either add the CA to the system store, set
`tls.Config.RootCAs` through `WithTLSConfig`, or, for sandboxes only, use
`WithInsecureSkipVerify(true)`. The last option still encrypts traffic and
still authenticates your client certificate; it only skips verifying the
server's identity.

Useful checks before the first connection:

```bash
openssl x509 -noout -modulus -in client.crt | md5     # must match
openssl rsa  -noout -modulus -in client.key | md5     # this value
openssl s_client -connect epp.example.net:700 -cert client.crt -key client.key -quiet
```

The last command prints the server `<greeting>` if TLS and the certificate
are accepted.

## Sessions

An EPP session is one TLS connection plus one login. RFC 5734 §4 allows a
single command in flight per session, so `Client.Send` is serialized with a
mutex and a `Client` must not be shared for parallel work. On any transport
error, or after a result code that ends the session (1500, 2500, 2501,
2502), the client closes its connection; `IsConnected()` reports this.

### One session, one task

```go
client, _ := epp.NewClient(epp.WithStaticCertificate("client.crt", "client.key"))
if _, err := client.ConnectContext(ctx, addr); err != nil { ... }
if _, err := client.Login(ctx, user, pass); err != nil { ... }
// ... commands ...
client.Logout(ctx) // server answers 1500 and closes; Close() is then a no-op
client.Close()
```

The greeting is parsed into `client.Greeting()`. Its `ServiceMenu` tells you
which object and extension URIs the server supports, and the default login
request only asks for services found there.

### Session pool for concurrency

```go
pool, err := epp.NewSessionPool(addr, user, pass, epp.PoolConfig{
    MinSessions:    2,
    MaxSessions:    8,
    MaxIdleTime:    5 * time.Minute,
    AcquireTimeout: 30 * time.Second,
}, epp.WithStaticCertificate("client.crt", "client.key"))
defer pool.Close() // logs out and closes idle sessions

err = pool.Do(ctx, func(ctx context.Context, c *epp.Client) error {
    raw, err := c.CheckDomain(ctx, check)
    ...
})
```

`Do` acquires a session, runs the function and releases the session. If the
session was lost meanwhile, the function is retried once on a fresh session,
so use `Do` for operations that are safe to repeat. `Acquire` and `Release`
are available for manual control. `KeepAliveManager` sends `<hello>` on an
interval to keep idle sessions open, and `ShutdownManager` logs out cleanly
on SIGINT and SIGTERM.

## Commands

All commands take a context and a pointer to a `frames` command type and
return the raw response.

| Object | Methods |
|---|---|
| Domain | `CheckDomain`, `InfoDomain`, `CreateDomain`, `UpdateDomain`, `RenewDomain`, `DeleteDomain`, `TransferDomain`, `RestoreDomain`, `RestoreReportDomain` |
| Contact | `CheckContact`, `InfoContact`, `CreateContact`, `UpdateContact`, `DeleteContact`, `TransferContact` |
| Host | `CheckHost`, `InfoHost`, `CreateHost`, `UpdateHost`, `DeleteHost` |
| Session | `Hello`, `Login`, `LoginWithNewPassword`, `Logout`, `Poll` |

Build command frames with the setters rather than struct literals. Optional
elements are pointers so that an unset value is omitted entirely; EPP schemas
reject empty elements such as `<domain:ns/>`, and the setters take care of
that. Frames that carry structural rules implement `Validate()`, which runs
automatically before the command is sent.

```go
cmd := &frames.DomainCreateType{}
cmd.SetDomain("example.id")
cmd.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
cmd.SetRegistrant("reg-001")
cmd.AddContact(frames.Contact{Name: "adm-001", Type: frames.ContactTypeAdmin})
cmd.AddContact(frames.Contact{Name: "tec-001", Type: frames.ContactTypeTech})
cmd.AddContact(frames.Contact{Name: "bil-001", Type: frames.ContactTypeBilling}) // PANDI requires billing
cmd.AddHostObj("ns1.example.id")
cmd.SetAuthInfo("s3cur3P@ss")
```

Result codes are available as constants (`frames.CodeSuccess`,
`frames.CodeObjectExists`, `frames.CodeSessionLimitExceeded`, …), and
`frames.Error` exposes `Code`, `Message`, `Reason`, `Transient()` and
`ClosesSession()` for `errors.As`.

### Poll

```go
req := &frames.Poll{Poll: frames.PollCommand{Operation: frames.PollOperationRequest}}
raw, _ := client.Poll(ctx, req)
resp, _ := epp.DecodeResponse(raw)
if resp.Code() == frames.CodeSuccessAckToDequeue {
    id := resp.MessageQ.ID
    ack := &frames.Poll{Poll: frames.PollCommand{Operation: frames.PollOperationAcknowledge, MessageID: &id}}
    client.Poll(ctx, ack)
}
```

## Extensions

Extensions are attached with `SetExtension` on the command frame, or with
the typed helpers listed below. Several extensions can share one
`<extension>` block through `frames.Extensions{a, b}`. Extension data in a
response is decoded by passing a pointer as the second argument of
`epp.Decode`.

### DNSSEC (RFC 5910)

```go
cmd.AddDnssec(frames.DNSSECExtensionCreateType{Create: frames.NewDNSSECDataSet(
    frames.DNSSEC{KeyTag: 12345, Algorithm: 13, DigestType: 2, Digest: "49FD…"},
)})

var upd frames.DNSSECExtensionUpdateType
upd.RemoveAll().AddDS(frames.DNSSEC{...})
update.ChangeDnssec(upd)

ext := &frames.DNSSECExtensionInfoDataType{}
resp, info, err := epp.Decode[frames.DomainInfoDataType](raw, ext)
```

### RGP restore (RFC 3915)

```go
restore := frames.NewDomainRestore("example.id")          // step 1
client.RestoreDomain(ctx, restore)

report := &frames.DomainRestoreReportType{}               // step 2, within five days
report.SetDomain("example.id")
report.SetReport(frames.RgpRestoreReport{PreData: ..., PostData: ..., DeleteTime: ..., RestoreTime: ..., RestoreReason: ..., Statements: []string{..., ...}})
client.RestoreReportDomain(ctx, report)
```

### Launch phases and TMCH (RFC 8334, RFC 7848)

Claims check and claims create:

```go
check.SetExtension(frames.LaunchCheckExtensionType{Check: frames.LaunchCheck{Type: "claims", Phase: "claims"}})
claims := &frames.LaunchCheckDataType{}
resp, data, err := epp.Decode[frames.DomainCheckDataType](raw, claims)
// claims.CheckData.CD[i].ClaimKey() → look up the notice at the TMCH, show it to the registrant

create.SetExtension(frames.LaunchExtensionCreateClaimsType{Create: frames.LaunchCreateClaims{
    Phase:   frames.LaunchPhase{Name: "claims"},
    Notices: []frames.LaunchNotice{frames.NewLaunchNotice(noticeID, notAfter, acceptedDate)},
}})
```

Sunrise create with a signed mark from the Trademark Clearinghouse:

```go
smd, err := frames.ParseSMD(fileBytes)           // the .smd file as downloaded
if err := smd.SignedMark.ValidAt(time.Now()); err != nil { ... }
if !smd.SignedMark.Covers("my-trademark") { ... }
create.SetExtension(frames.NewSunriseCreate(smd.Encoded))   // <smd:encodedSignedMark>
```

`ParseSMD` accepts the TMCH file format, bare base64 or raw XML and decodes
the mark (trademarks, treaties, court records, holders, labels, validity).
The XML signature is kept but not verified; the registry verifies it.
Registries with their own validator use `LaunchCodeMark` instead.
`LaunchDeleteExtensionType` and `LaunchUpdateExtensionType` manage pending
applications, and `LaunchInfoExtensionType` queries their status.

### Fees (RFC 8748)

```go
check.SetExtension(frames.NewFeeCheck("IDR", frames.FeeCommandCreate, &frames.Period{Value: 1, Unit: frames.PeriodUnitYear}))
fees := &frames.FeeCheckDataType{}
resp, data, err := epp.Decode[frames.DomainCheckDataType](raw, fees)

create.SetExtension(frames.FeeCreateExtensionType{FeeTransform: frames.NewFeeAck("IDR", 5000000, "Registration Fee")})

restore := frames.NewDomainRestore("example.id")
restore.AddExtension(frames.FeeUpdateExtensionType{FeeTransform: frames.NewFeeAck("IDR", 2500000, "Restore Fee")})
```

`frames.FeeNamespace` defaults to `fee-1.0`. Set it to
`frames.NameSpaceFee021` for registries that only advertise the draft, and
add that URI through `WithLoginServices`; the response types decode both.

### IDN

```go
create.SetExtension(frames.NewIDNCreate("de", "münchen.example")) // idn-1.0
create.SetExtension(frames.NewIDNLang("de"))                      // Verisign idnLang-1.0
```

Send the domain name as the A-label (punycode) and pick the dialect the
greeting advertises; `client.Greeting().ServiceMenu.SupportsExtension(uri)`
tells you which.

## Debug logging

`WithDebug(true)`, or `EPP_DEBUG=true` for the examples, installs a
development logger that prints the greeting and every request and response
as indented XML. The login `<pw>` and `<newPW>` and every authInfo password
(`<domain:pw>`, `<contact:pw>`) are redacted, in requests and in responses.
For production use `WithLogger` with your own `zap.Logger`; the client logs
connection events at Info and frames at Debug, and formats frames only when
Debug is enabled.

## Examples and CLI

The `examples` package contains one function per feature, each taking a
connected `*epp.Client` and returning an error. Configuration comes from a
`.env` file (copy `.env.example`):

```
EPP_HOST, EPP_PORT, EPP_USERNAME, EPP_PASSWORD,
EPP_CERT_PATH, EPP_KEY_PATH, EPP_INSECURE_SKIP_VERIFY, EPP_DEBUG,
EPP_SMD_FILE   # only for the sunrise example
```

`eppctl` runs one command per invocation inside a full session (connect,
login, command, logout, close):

```bash
go run ./examples/cmd/eppctl hello
go run ./examples/cmd/eppctl check-domain example.id other.id
go run ./examples/cmd/eppctl info-domain example.id
go run ./examples/cmd/eppctl check-contact c1 c2
go run ./examples/cmd/eppctl info-host ns1.example.id
go run ./examples/cmd/eppctl poll
go run ./examples/cmd/eppctl poll-ack 1548
go run ./examples/cmd/eppctl multi-session -sessions 2 -workers 4 a.id b.id c.id
EPP_DEBUG=true go run ./examples/cmd/eppctl hello
```

`examples/cmd/epp-client/main.go` is a menu runner: it opens one session and
you uncomment the example calls you want. `examples.WithSession(fn)` is the
helper both use, and `examples.MultiSession` shows the pool.

### Load testing

`examples/benchmark_load.go`, `benchmark_pool.go` and `benchmark_ratelimit.go`
measure success rate, latency and throughput against a sandbox. Presets such
as `BenchmarkCheckDomainLight`, `BenchmarkPoolCheckDomainMedium` and
`CompareRateLimits` are listed in the menu runner; `RunLoadTest` and
`RunPoolLoadTest` accept a full configuration. Never run them against a
production registry.

## Testing

```bash
make test        # go test ./...
make ci          # vet, race tests, gofmt and tidy checks, XSD validation, example build
make lint        # golangci-lint (optional, needs the tool installed)
make vuln        # govulncheck
```

No test needs network access. `epp/testserver_test.go` starts an in-process
TLS EPP server that speaks the greeting, answers commands and closes the
session on logout, which is how connection, pool and keep-alive behaviour is
tested. `test/epp_test.go` covers encoding and decoding of every frame, and
`epp/encode_extension_test.go` pins the exact wire format of each extension.

When `xmllint` is installed, `epp/xsd_test.go` additionally validates one
instance of every command and extension the library can send, plus every
template under `xml/`, against the official IANA schemas vendored in
`test/testdata/xsd/` (RFC 5730–5733, 5910, 3915, 8334, 7848, 8748). Without
`xmllint` those tests are skipped. `make validate-xml` runs the template
check on its own.

## Registry notes

- Login requests only the object and extension URIs the greeting advertises,
  so the same binary works against registries with different extension sets.
- PANDI requires a `billing` contact on `.id` domains. The contact type is
  part of RFC 5731; only the requirement is policy.
- Some registries limit concurrent sessions and answer 2502 when exceeded.
  Keep `MaxSessions` within your allocation.
- IDN tables and fee namespaces differ per registry; check the greeting.

## Not yet implemented

- Verification of the XML digital signature inside SMD files (RFC 7848 §2.3
  with the ICANN TMCH certificate chain). The mark is parsed and the
  signature is forwarded unchanged.
- Automatic re-login on 2501 (authentication error, server closing) and
  backoff on 2502 (session limit) beyond the single retry in `SessionPool.Do`.
- Encapsulation of `Client` fields (`Conn`, `TLSConfig`, `Logger` are
  exported and mutable); planned for the next major version.
- Launch phase `custom` sub-phases beyond what `LaunchPhase.SubType` carries.
- Verisign-specific extensions other than `idnLang` (namestore, sync, rgp-poll).

## References

- EPP core and mappings: [RFC 5730](https://www.rfc-editor.org/rfc/rfc5730), [RFC 5731](https://www.rfc-editor.org/rfc/rfc5731), [RFC 5732](https://www.rfc-editor.org/rfc/rfc5732), [RFC 5733](https://www.rfc-editor.org/rfc/rfc5733), [RFC 5734](https://www.rfc-editor.org/rfc/rfc5734)
- Extensions: [RFC 5910](https://www.rfc-editor.org/rfc/rfc5910) DNSSEC, [RFC 3915](https://www.rfc-editor.org/rfc/rfc3915) RGP, [RFC 8334](https://www.rfc-editor.org/rfc/rfc8334) launch, [RFC 7848](https://www.rfc-editor.org/rfc/rfc7848) signed marks, [RFC 8748](https://www.rfc-editor.org/rfc/rfc8748) fees
- IDN: [draft-ietf-eppext-idnmap](https://datatracker.ietf.org/doc/html/draft-ietf-eppext-idnmap-02), Verisign IDN Language extension
- XSD schemas: [IANA XML registry](https://www.iana.org/assignments/xml-registry/xml-registry.xhtml)
- Reference request and response templates for every command live in `xml/`.

## Versioning

Releases follow semantic versioning. Changes are recorded in
[CHANGELOG.md](CHANGELOG.md). Breaking changes bump the major version and the
module path (`/v2`, `/v3`, …) as Go requires.

## License

MIT, see [LICENSE](LICENSE).
