# TODO Perbaikan — epp-pandi-client

Hasil audit 2026-11-13 dan status pengerjaannya. Rincian perubahan ada di [CHANGELOG.md](CHANGELOG.md).

Legenda: `[x]` selesai dan tercakup test, `[ ]` belum dikerjakan.

---

## P0 — Bug yang menghasilkan XML tidak valid atau crash

- [x] **`ExtensionBlock` ter-marshal sebagai `<extension><Value>…`** — DNSSEC dan Launch kini keluar sebagai `<extension><secDNS:create …>`. Fix: `ExtensionBlock.MarshalXML` (`frames/create_domain.go`). Test: `epp/encode_extension_test.go`.
- [x] **Struct `omitempty` selalu di-emit kosong** (`<domain:period unit="">0`, `<domain:ns />`, `<contact:voice x="" />`, `<secDNS:rem />`, `<secDNS:add />`, `<secDNS:chg />`) — field diubah ke pointer; setter tetap sama bagi pemanggil. Breaking untuk yang mengisi struct literal langsung (lihat CHANGELOG).
- [x] **`test/` tidak compile** — diperbaiki; pembanding XML dibuat whitespace-insensitive. Ekspektasi lama yang justru mengharuskan `<domain:ns />` kosong juga dikoreksi.
- [x] **Nil pointer panic di `addNameSpaceAlias`** — kini `Encode` mengembalikan `ErrUnknownNamespace`.
- [x] **Bug `SessionPool`** — `MaxIdleTime` berfungsi, tidak ada lagi send-on-closed-channel setelah `Close()`, retry health-check dibatasi 3×, `ErrPoolExhausted` benar-benar dikembalikan, sesi idle di-logout saat `Close()`. Test: `epp/conn_fake_test.go` (`TestSessionPool*`).
- [x] **Benchmark tidak memuat sertifikat klien** — `benchmark_load/pool/ratelimit.go` kini memakai `WithStaticCertificate` + `WithInsecureSkipVerify` dari `.env`.
- [x] `DomainInfoType.SetAuthInfo` / `ContactInfoType.SetAuthInfo` nil-deref (ditemukan saat konversi pointer).

## P1 — Kepatuhan RFC 5730–5734 / RFC 5910 / kebiasaan registry ICANN

### Sesi & transport
- [x] Greeting di-parse: `frames.Greeting`, `frames.ParseGreeting`, `Client.Greeting()`; `Hello()` memperbarui greeting.
- [x] Login services tidak lagi hard-code: default `DefaultObjectURIs`/`DefaultExtensionURIs` disaring terhadap `<svcMenu>` greeting (RFC 5730 §2.9.1.1); `WithLoginServices` untuk daftar eksplisit.
- [x] `LoginWithNewPassword` (`<newPW>`).
- [x] TLS minimum 1.2 (RFC 5734 §9 / ICANN); `TLSConfig.MinVersion` pemanggil dihormati, bukan ditimpa.
- [x] `ConnectContext(ctx, addr)` + `WithTimeouts(Timeouts{Dial, Greeting, Read, Write})`; default read 30 s.
- [x] `Client.Send` diserialisasi dengan mutex (RFC 5734 §4). Test: `TestSendIsSerialized`. Keep-alive kini aman berbagi koneksi.
- [x] `<hello>` lewat `frames.Hello` dan satu jalur encode.
- [x] `Close()` men-nil-kan `Conn`; `IsConnected()` benar setelah close/logout.
- [x] **Sesi yang ditutup server (1500/2500/2501/2502) terdeteksi** di `Send` (koneksi ditutup, `IsConnected()` false) dan `SessionPool.Do(ctx, fn)` membuang sesi tersebut lalu mengulang `fn` sekali di sesi baru. Test: `TestSessionPoolDoRetriesLostSession`. Catatan: hanya untuk operasi yang aman diulang.

### Kode hasil & respons
- [x] Konstanta result code (`frames.CodeSuccess` … `CodeSessionLimitExceeded`), `frames.Error`, `Response.Code/Message/IsSuccess/Err/ClosesSession`.
- [x] Helper generik `epp.Decode[T](raw, ext)` dan `epp.DecodeResponse(raw)`.
- [x] `ContactInfoData` dan `HostInfoData`: elemen opsional jadi pointer.

### Transaction ID
- [x] clTRID aktif secara default (prefix `EPP`); `WithoutTransactionID()` untuk mematikan.
- [x] `TransactionIDGenerator.SetPrefix` thread-safe.

### Mapping objek
- [x] `frames.ContactType` enum (`admin|billing|tech`). Komentar "billing = ekstensi PANDI" di CLAUDE.md/AGENTS.md dikoreksi: `billing` adalah bagian RFC 5731.
- [x] `Poll` op=ack tanpa msgID ditolak di klien; op tidak dikenal ditolak.
- [x] `DNSSECRemove.Validate`, `DNSSECExtensionUpdate.Validate`, `DNSSECOrKeyData.Validate` (kosong = invalid). `sendCommand` memanggil `Validate()` otomatis lewat interface `epp.Validator`; `DomainCheckType/CreateType/UpdateType.Validate` ikut memvalidasi ekstensi.
- [x] `urgent` attr hanya di-emit bila `true`.
- [x] `AddAddr` → `AddHostObj`, `AddHostObject` → `AddHostAttr` (nama lama dipertahankan sebagai deprecated).
- [x] Helper `DNSSECExtensionUpdateType.RemoveAll/RemoveDS/AddDS/AddKeyData/SetMaxSigLife`.

### Ekstensi yang belum ada frame-nya
- [x] Fee extension RFC 8748 (`frames/fee.go`): `FeeCheckExtensionType`, `FeeCreate/Renew/Transfer/UpdateExtensionType`, tipe respons `FeeCheckDataType`, `FeeCreate/Renew/Transfer/Update/DeleteDataType`. Namespace dipilih lewat `frames.FeeNamespace` (default `fee-1.0`, bisa `fee-0.21`); tipe respons mendekode keduanya (test memakai template `fee-0.21` di repo). `fee-1.0` ditambahkan ke `DefaultExtensionURIs` dan hanya diminta bila server mengiklankannya. Contoh: `examples/fee_domain.go`.
- [x] TMCH `mark-1.0` / `signedMark-1.0` (RFC 7848) di `frames/mark.go`: tipe `Mark`, `Trademark`, `TreatyOrStatute`, `Court`, `SignedMark`, `EncodedSignedMark`, parser `ParseSMD` untuk file `.smd` TMCH (header + blok base64), `ValidAt`, `Covers`. Tanda tangan XML disimpan apa adanya, **tidak diverifikasi** (registry yang memverifikasi).
- [x] **Bug kepatuhan:** sunrise create sebelumnya mengirim `<launch:signedMark>` (tidak ada di RFC 8334). Kini `<smd:encodedSignedMark encoding="base64">` atau `<launch:codeMark>` sesuai §3.3.1, dengan validasi eksklusif. Template `xml/commands/extensions/launch-create-sunrise.xml` diperbaiki.
- [x] Launch info (RFC 8334 §3.2): `LaunchInfoExtensionType` + `DomainInfoType.SetExtension`; contoh `examples/launch_info_domain.go`.
- [x] Launch delete/update (RFC 8334 §3.4–3.5): `LaunchDeleteExtensionType`, `LaunchUpdateExtensionType`; `DomainDeleteType.SetExtension`. `claimKey`/`noticeID` kini membawa atribut `validatorID`; `LaunchInfoData.Mark` untuk `includeMark`.
- [x] IDN di `frames/idn.go`: `idn-1.0` (draft-ietf-eppext-idnmap, `<idn:data><idn:table>`) dan Verisign `idnLang-1.0` (`<idnLang:tag>`); keduanya di `DefaultExtensionURIs` dan hanya diminta bila diiklankan server. Contoh `examples/idn_domain.go` memilih dialek dari greeting.

## P2 — Kebersihan kode & pemeliharaan

### Modul & dependensi
- [x] `go mod tidy` (zap, godotenv kini direct).
- [x] Shim deprecated `ReadMessage`/`ReadEPPMessage` dan `MaxReadLimit` dihapus.
- [x] `aqwari.net/xml` dihapus; encoder di `epp/utils.go` kini murni `encoding/xml` (parse token → pohon → alias namespace → tulis dengan indentasi). Perbedaan output: deklarasi `xmlns="…"` default yang redundan tidak lagi ditulis, hanya `xmlns:prefix`; dan `xmlns:prefix` kini atribut pertama. Ekstensi bersarang dengan namespace berbeda mendapat deklarasinya sendiri.

### `epp/`
- [x] Komentar RFC di semua method perintah (`domain.go`, `contact.go`, `host.go`, `poll.go`, `conn.go`).
- [x] `sendCommand(ctx, data, objectName)`; `KeepAliveManager` pakai `sync.Once`/`atomic.Bool`; `ShutdownManager` aman terhadap client nil; backoff dengan jitter ±25 %; `MaxReadLimit` duplikat dihapus; XML request di-log sebelum write.
- [x] Server EPP tiruan in-process (`epp/testserver_test.go`) untuk test sesi, serialisasi, dan pool.
- [ ] Enkapsulasi field `Client` (`Conn`, `TLSConfig`, `Logger` masih exported & mutable). Ditunda karena breaking lebih luas; lakukan di major berikutnya.

### `frames/`
- [x] `DomainChekDataType` → `DomainCheckDataType` (alias deprecated dipertahankan); `Authinfo` → `AuthInfo`; typo komentar dibersihkan; header "created by" berulang diganti `doc.go`.
- [ ] Setter inkonsisten (`SetMultiDomain`/`SetMultiContact`/`SetMultiHost`) — biarkan sampai major berikutnya; tambahkan alias `SetNames` bila diperlukan.
- [ ] Pindahkan test decode dari `test/` ke `frames/*_test.go` agar coverage per paket terlihat.

### `examples/`
- [x] Semua contoh seragam: `func X(client *epp.Client) error`, decode lewat `epp.Decode`, tidak ada `log.Fatalf`/`client.Conn.Close()`; contact/host tidak lagi login sendiri tanpa logout.
- [x] `examples/session.go` (`WithSession`), `examples/multi_session.go`, `examples/cmd/eppctl` (satu perintah per eksekusi), `examples/cmd/epp-client` memakai `WithSession` + `must`.
- [x] `frames.Extensions` untuk beberapa ekstensi dalam satu `<extension>` (mis. RGP restore + fee); `NewDomainRestore`, `DomainRestoreType.AddExtension`, `DomainRestoreReportType.SetReport` + validasi field wajib laporan.
- [x] `poll_ack.go` kosong dihapus; `gofmt` dan `go vet` bersih.

### Dokumentasi & tooling
- [x] `Readme.md` dan `docs/` disesuaikan (path `examples/cmd/...`, TLS 1.2, nama tipe baru, `eppctl`).
- [x] `CHANGELOG.md`, `Makefile`, `.github/workflows/ci.yml` (gofmt, tidy-diff, vet, `go test -race`, build examples).
- [ ] Tag versi semver pertama setelah perubahan breaking ini (mis. `v0.2.0`) agar pengguna bisa pin.
- [ ] Satukan bahasa dokumentasi (docs/ Indonesia, README/AGENTS Inggris) atau sediakan keduanya.

---

## Netral registry

Modul kini tidak lagi mengandalkan hal khusus PANDI: daftar layanan login disaring dari greeting, semua ekstensi (secDNS, rgp, launch, fee, idn, idnLang) opsional, dan tidak ada konstanta PANDI di `epp/` maupun `frames/`. Yang masih bernuansa PANDI hanya nilai contoh di `examples/` (`.id`, kontak `billing`) dan `docs/`.

## Belum diverifikasi terhadap server PANDI

Seluruh perubahan diverifikasi dengan unit test dan server EPP tiruan, bukan dengan server PANDI. Yang perlu dicoba di sandbox:

1. `EPP_DEBUG=true go run ./examples/cmd/eppctl hello` — pastikan greeting ter-parse (lihat log `Connected to EPP server` berisi `objURI`/`extURI`).
2. `eppctl check-domain <nama>` — pastikan login diterima dengan daftar layanan hasil irisan greeting. Bila PANDI tidak mengiklankan `launch-1.0`/`rgp-1.0`, ekstensi itu otomatis tidak diminta.
3. Create domain dengan DNSSEC (`examples.CreateDomainWithDNSSEC`) — ini jalur yang sebelumnya pasti ditolak karena `<Value>`.
5. Fee: cek greeting PANDI untuk `fee-1.0` vs `fee-0.21`; bila hanya 0.21, set `frames.FeeNamespace = frames.NameSpaceFee021` dan tambahkan URI itu lewat `WithLoginServices` (default hanya meminta 1.0).
4. `eppctl multi-session -sessions 2 -workers 4 …` — pastikan batas sesi PANDI tidak terlampaui (2502).
