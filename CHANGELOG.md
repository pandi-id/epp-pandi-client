# Changelog

All notable changes to this library are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/) and versions follow semver.

## [Unreleased] — 2026-11-13

This release contains **breaking changes** in `frames/` made to produce
schema-valid XML. See "Changed" for the migration notes.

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

### Deprecated
- `frames.DomainChekDataType` (alias of `DomainCheckDataType`),
  `DomainCreateType.AddAddr` (use `AddHostObj`), `DomainCreateType.AddHostObject`
  (use `AddHostAttr`).
