# Changelog

All notable changes to this library are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/) and versions follow semver.

## [Unreleased]

### Fixed
- `HostAddress` with no `IP` was sent as `<host:addr ip="">` /
  `<domain:hostAddr ip="">`, which host-1.0.xsd and domain-1.0.xsd reject
  (servers that validate requests answer 2001). The version is now inferred
  from the address: `v6` for an IPv6 address, otherwise `v4` (the schema
  default). Applies to host create/update and domain `hostAttr`.
- `ContactTransferType.Validate` no longer requires authInfo for `op=query`;
  RFC 5733 Section 3.1.3 makes it optional. A transfer request still needs it.

## [2.0.4] — 2026-11-20

### Changed
- Repository moved to https://github.com/pandi-id/epp-pandi-client; the module
  path is now `github.com/pandi-id/epp-pandi-client/v2`. Update imports from
  `github.com/teknispandi/...` (or `github.com/al0fayz/...`) to the new path.
  No API changes.
- `go.mod` retracts v2.0.3: that tag declares the `teknispandi` module path,
  so `go get` from `pandi-id` rejects it.

## [2.0.3] — 2026-11-17

### Added
- MIT `LICENSE` file.

### Changed
- Repository moved to https://github.com/teknispandi/epp-pandi-client; the
  module path is now `github.com/teknispandi/epp-pandi-client/v2`. Tags
  v2.0.0–v2.0.2 were pushed to the new repository for history but carry the
  old module path and cannot be fetched with `go get` from it; v2.0.3 is the
  first version usable from the new path.
- Minimum Go version lowered from 1.26 to 1.23 (`golang.org/x/time` pinned to v0.12.0).
- `go.mod` retracts v2.0.0 and v2.0.1, which emitted schema-invalid XML in a
  few commands; `go get` resolves to v2.0.2 or newer automatically.
- Retryable network errors are timeouts, `ECONNRESET` and `EPIPE`; the
  deprecated `net.Error.Temporary` is no longer consulted.
- Lint clean (errcheck, staticcheck, unused); `make lint` and `make vuln`
  targets; package documentation for `epp`.

## [2.0.2] — 2026-11-13

### Fixed
- Debug logging redacted only the login `<pw>` and `<newPW>`. AuthInfo
  passwords (`<domain:pw>`, `<contact:pw>`, with or without `roid`) were
  logged in clear text: in requests (create, transfer, info with authInfo)
  and in responses, which were not redacted at all (`<domain:infData>`
  returns authInfo to the sponsoring registrar). Every `pw` element, prefixed
  or not, is now redacted, and responses go through the same redaction as
  requests. Only the log is affected; `Send` still returns the raw response.

### Changed
- `Send` formats the request/response log text (redaction and indentation)
  only when the logger has Debug enabled, so the default no-op logger costs
  nothing per command.

## [2.0.1] — 2026-11-13

Correctness release: every change below makes the client emit XML that
validates against the IANA schemas, which 2.0.0 did not in a few places.
Code that builds the affected frames through the setters is unaffected;
code that fills these structs by literal needs the adjustments noted.

### Changed (API, relative to 2.0.0)
- `DomainRenew.ExpireDate` is `frames.Date` (xs:date) instead of `time.Time`.
- `ContactTransferType` now has `Command.Transfer` / `Command.Operation`
  (op attribute); build it with `frames.NewContactTransfer`.
- `RgpRestoreReport` lost its `Op` field; the report sits in
  `RgpRestoreElement.Report`. `SetReport` is unchanged for callers.
- `LoginServices.ServiceExtension` is a pointer; `HostUpdate.Change` is `*HostChange`.
- `Validate` now rejects domain/contact create without `authInfo`, mixed
  `hostObj`/`hostAttr`, and host updates without add/rem/chg.

### Fixed
- `DomainRenew.ExpireDate` is now `frames.Date` and marshals as `YYYY-MM-DD`
  (`xs:date`, RFC 5731 §3.2.3) instead of an RFC 3339 timestamp, which
  schema-validating registries rejected. `SetExpDate(time.Time)` keeps working;
  `SetCurExpDate("YYYY-MM-DD")` was added.

### Fixed (schema audit)
- `<login>` emitted an empty `<svcExtension/>` when no extension URI was
  requested; epp-1.0.xsd requires at least one `<extURI>` inside it. The
  element is now omitted (`LoginServices.ServiceExtension` is a pointer;
  use `frames.NewLogin` / `SetExtensionURIs`). `Login.Validate` enforces the
  schema minimums (clID ≥ 3, pw ≥ 6 characters, ≥ 1 objURI).
- Host `<update>` always emitted an empty `<host:chg/>`; host-1.0.xsd chgType
  requires `<name>`. `HostUpdate.Change` is now `*HostChange` and
  `HostUpdateType.Validate` requires add, rem or chg.
- Domain and contact `<create>` now require `authInfo` in `Validate`, as the
  XSD createType does (`authInfo` is not optional in either schema).

### Added
- `frames.NullAuthInfo()` → `<authInfo><null/></authInfo>` to clear a domain's
  authorization info in `<update><chg>` (RFC 5731 §3.2.5).
- `DomainPanDataType`, `ContactPanDataType`, `HostPanDataType` for pending-action
  notifications delivered through `<poll>` (RFC 5731/5733/5732 §3.3).
- `HostCreateType.Validate`.

### Fixed (XSD validation)
Every encodable frame and every template under `xml/` is now validated with
xmllint against the IANA schemas vendored in `test/testdata/xsd/`
(`TestFramesValidateAgainstXSD`, `TestTemplatesValidateAgainstXSD`, `make validate-xml`).
That pass found and fixed:
- `<contact:transfer>` lacked the mandatory `op` attribute on the EPP
  `<transfer>` element. `ContactTransferType` now mirrors the domain shape
  (`Command.Transfer` + `Command.Operation`); use `frames.NewContactTransfer`.
- The RGP restore report body was emitted directly under `<rgp:restore>`;
  rgp-1.0.xsd requires it inside `<rgp:report>`. `RgpRestoreReport` lost its
  `Op` field; `SetReport` builds the correct nesting. One or two statements
  are accepted (schema `maxOccurs="2"`), not exactly two.
- `<domain:ns>` is a schema choice: `hostObj`+ or `hostAttr`+, never both.
  `NameServer.Validate` enforces it (called from domain create/update).
- Templates: identifiers longer than 16 characters (eppcom clIDType),
  odd-length DNSSEC digests, `rem`/`add` order in the DNSSEC update, files that
  held several XML documents (now one document per file), the RFC 5730
  abstract `obj` namespace example, and the fee check response moved to the
  fee-1.0 layout.


## [2.0.0] — 2026-11-13

Module path is now `github.com/teknispandi/epp-pandi-client/v2` (Go semantic
import versioning for a major release). This release contains **breaking
changes** in `frames/` made to produce schema-valid XML; see "Changed" for
the migration notes. Earlier tags (`v1.0.x`, `v1.1.0`) keep the old path.

### Fixed
- Extensions attached through `ExtensionBlock` (DNSSEC create/update, Launch
  check/create) were emitted as `<extension><Value>…</Value></extension>`.
  `ExtensionBlock` now implements `MarshalXML` and the wrapper element is gone.
- Unset optional elements were emitted empty (`<domain:period unit="">0</domain:period>`,
  `<domain:ns/>`, `<contact:voice x=""/>`, `<secDNS:rem/>`, `<secDNS:add/>`,
  `<secDNS:chg/>`), which EPP schemas reject. The affected fields are now pointers.
- `Encode` panicked (nil dereference) on an unregistered XML namespace; it now
  returns `ErrUnknownNamespace`.
- `SessionPool`: `MaxIdleTime` never triggered; `Release` after `Close` could
  panic on a closed channel; `Acquire` could recurse without bound when the
  health check kept failing; `ErrPoolExhausted` is now actually returned.
- `DomainInfoType.SetAuthInfo` and `ContactInfoType.SetAuthInfo` dereferenced a nil pointer.
- `KeepAliveManager.Stop` could close its channel twice; `ShutdownManager`
  dereferenced a nil client.
- `IsConnected` stayed true after `Close`.
- `test/` package did not compile.
- Benchmarks never loaded the client certificate and so could not connect.

### Added
- `Client.Send` is serialized with a mutex (RFC 5734 §4: one command in flight
  per session), making keep-alive safe alongside user commands.
- Greeting parsing: `frames.Greeting`, `frames.ParseGreeting`, `Client.Greeting()`.
  Default login services are now filtered against the server's `<svcMenu>`.
- `WithLoginServices`, `WithTimeouts`, `WithoutTransactionID`, `Client.ConnectContext`,
  `Client.LoginWithNewPassword`.
- `frames.Hello`, result code constants (`frames.CodeSuccess` …), `frames.Error`,
  and `Response.Code/Message/IsSuccess/Err/ClosesSession`.
- Generic `epp.Decode[T]` and `epp.DecodeResponse` helpers.
- `frames.ContactType` enum (`admin`, `billing`, `tech`).
- `DNSSECExtensionUpdateType` helpers (`RemoveAll`, `RemoveDS`, `AddDS`,
  `AddKeyData`, `SetMaxSigLife`) and `Validate` on DNSSEC and domain command types.
  Validation runs automatically before a command is sent.
- Examples: `examples.WithSession`, `examples.MultiSession`, and the per-command
  CLI `examples/cmd/eppctl`.
- In-process fake EPP server for unit tests; pool and session tests.
- GitHub Actions CI, Makefile, this changelog.

### Changed (breaking)
- `DomainCreate.Period`, `DomainCreate.NameServer`, `DomainAddRemove.NameServer`,
  `DomainTransfer.Period`, `DomainRenew.Period` are now `*Period` / `*NameServer`.
  Setters (`SetPeriod`, `AddHostObj`, …) are unchanged for callers.
- `ContactCreate.Voice/Fax`, `ContactChange.Voice/Fax` are `*E164Type`;
  `ContactInfo.AuthInfo`, `ContactTransfer.AuthInfo` are `*AuthInfo`.
- `ContactInfoData.Voice/Fax/AuthInfo/Disclose/UpdateDate/TransferDate` and
  `HostInfoData.UpdateDate/TransferDate` are pointers.
- `DNSSECExtensionUpdate.Remove/Add` are pointers; `ChangeMaxSignatureLife int`
  became `Change *DNSSECChange`.
- `DomainTransfer.Authinfo` renamed to `AuthInfo`.
- `frames.Contact.Type` is `ContactType` (string constants still assign).
- `DomainCreateBuilder.WithContact` takes `frames.ContactType`.
- A clTRID generator (prefix `EPP`) is installed by default; use
  `WithoutTransactionID` to disable.
- Minimum TLS version is 1.2 (was 1.3); `tls.Config.MinVersion` is honoured.
- Default read timeout is 30 s (was 10 s).
- `ReadMessage` / `ReadEPPMessage` deprecated shims and `MaxReadLimit` were removed.
- Example functions take `*epp.Client` and return `error` instead of calling
  `log.Fatalf` or logging in on their own.

### Added (second pass, same day)
- Fee extension (RFC 8748): `frames/fee.go` command and response types,
  `frames.FeeNamespace` switch (fee-1.0 default, fee-0.21 supported),
  `NewFeeCheck`, `NewFeeAck`; `fee-1.0` added to `DefaultExtensionURIs`.
- Launch info (RFC 8334 §3.2): `LaunchInfoExtensionType`; `DomainInfoType`,
  `DomainRenewType` and `DomainTransferTypeCommand` gained `SetExtension`.
- `frames.Extensions` to send several extensions in one `<extension>` block;
  `NewDomainRestore`, `DomainRestoreType.AddExtension`,
  `DomainRestoreReportType.SetReport` with required-field validation.
- `Send` closes the connection after 1500/2500/2501/2502 results
  (`frames.CodeClosesSession`); `SessionPool.Do` runs a function on a pooled
  session and retries once on a fresh session when the previous one was lost.
- Examples `fee_domain.go`, `launch_info_domain.go`.

### Added (third pass — registry-neutral extensions)
- TMCH (RFC 7848): `frames/mark.go` with `Mark`, `Trademark`, `TreatyOrStatute`,
  `Court`, `SignedMark`, `EncodedSignedMark`, `ParseSMD` (TMCH `.smd` files,
  bare base64 or raw XML), `ValidAt`, `Covers`. Signatures are retained, not verified.
- Launch (RFC 8334): `LaunchCodeMark`, `NewSunriseCreate`, delete/update
  extensions (§3.4, §3.5), `validatorID` on `claimKey` and `noticeID`,
  `LaunchInfoData.Mark`, `NewLaunchNotice`; `DomainDeleteType.SetExtension`.
- IDN: `frames/idn.go` with `idn-1.0` (draft-ietf-eppext-idnmap) and Verisign
  `idnLang-1.0`; both added to `DefaultExtensionURIs`.
- Examples `idn_domain.go`, `tmch_smd.go`; `CreateDomainLaunchSunrise` reads
  a real `.smd` file from `EPP_SMD_FILE`.

### Fixed (third pass)
- Sunrise create emitted `<launch:signedMark>`, which RFC 8334 does not define;
  it now emits `<smd:encodedSignedMark encoding="base64">` (or `<launch:codeMark>`).
  The XML template `launch-create-sunrise.xml` was corrected as well.

### Changed (third pass, breaking)
- `LaunchCreateSunrise.SignedMark string` replaced by
  `EncodedSignedMark *EncodedSignedMark` and `CodeMarks []LaunchCodeMark`.
- `LaunchNotice.NoticeID` is `LaunchNoticeID{ValidatorID, Value}` (use `NewLaunchNotice`).
- `LaunchCD.ClaimKey` field replaced by `ClaimKeys []LaunchClaimKey` and a `ClaimKey()` method.

### Changed (second pass)
- `aqwari.net/xml` dependency removed; the encoder is stdlib only. Output no
  longer carries the redundant default `xmlns="…"` next to `xmlns:prefix`, and
  `xmlns:prefix` is now the first attribute.
- `DomainRestoreType.Extension` is `*ExtensionBlock` (was `*RgpUpdateType`);
  `SetDomain` installs the RGP restore request automatically.

### Migrating from v1.1.1 / v1.1.2
Those tags (published between the audit and this release) shipped early
versions of some of the same features under different names:
- `frames.FeeAmount` → `frames.Fee`; `FeeTxnAck` → `FeeTransform`;
  `FeeCheckExtensionType.Check` → fields `Currency`/`Commands` on the type itself;
  `FeeCheckData.Items` → `CD`; `FeeCommandQuery` → `FeeCheckCommand`;
  `FeeCommandResponse` → `FeeCommandData`. Default namespace is now `fee-1.0`
  (set `frames.FeeNamespace = frames.NameSpaceFee021` for the draft).
- `frames.Greeting.ServerName` → `ServerID`; `ServiceMenu.Extensions.ExtURIs` →
  `ServiceMenu.ExtensionURIs`. The DCP block is kept as `Greeting.DCP`.
- `frames.LaunchCD.ClaimKey` (pointer) → `ClaimKeys` slice plus `ClaimKey()` method.
- `frames.Disclose` children are now empty typed elements (`DiscloseTypedField`,
  `EmptyTag`) as RFC 5733 §2.9 requires; build with `NewDisclose(flag).WithEmail()…`
  and attach with `SetDisclose` / `ChangeDisclose`.
- `examples/helpers.go` was removed; use `epp.Decode` / `epp.DecodeResponse`.
- `SetContactID` is the canonical spelling; `SetContactId` remains as a
  deprecated alias.

### Deprecated
- `frames.DomainChekDataType` (alias of `DomainCheckDataType`),
  `DomainCreateType.AddAddr` (use `AddHostObj`), `DomainCreateType.AddHostObject`
  (use `AddHostAttr`).
