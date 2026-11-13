# RFC Reference

Referensi lengkap RFC dan XSD yang menjadi landasan implementasi library EPP PANDI Client.

---

## RFC Inti

### RFC 5730 — EPP Core Protocol

**URL**: https://www.rfc-editor.org/rfc/rfc5730.html  
**Judul**: Extensible Provisioning Protocol (EPP)

Mendefinisikan protokol inti EPP meliputi:
- Format pesan XML dan namespace EPP
- Struktur command/response
- Kode hasil (result codes)
- Manajemen sesi (login/logout)
- Mekanisme Hello/Greeting

#### Sections Penting

| Section | Topik                                    | Relevansi Kode                        |
|---------|------------------------------------------|---------------------------------------|
| §2      | Protocol Description                     | `epp/conn.go` — Connect, Hello        |
| §2.9    | EPP Command/Response Structure           | `frames/response.go`                  |
| §2.9.1.1| `<login>` Command                        | `epp/conn.go` — Login()               |
| §2.9.1.2| `<logout>` Command                       | `epp/conn.go` — Logout()              |
| §3.0    | Result Codes                             | Error code constants                  |

#### Result Codes (RFC 5730 §3.0)

```
1xxx — Sukses
  1000  Command completed successfully
  1001  Command completed successfully; action pending
  1300  Command completed successfully; no messages
  1301  Command completed successfully; ack to dequeue
  1500  Command completed successfully; ending session

2xxx — Error
  2000  Unknown command
  2001  Command syntax error
  2002  Command use error
  2003  Required parameter missing
  2004  Parameter value range error
  2005  Parameter value syntax error
  2100  Unimplemented protocol version
  2101  Unimplemented command
  2102  Unimplemented option
  2103  Unimplemented extension
  2104  Billing failure
  2105  Object is not eligible for renewal
  2106  Object is not eligible for transfer
  2200  Authentication error
  2201  Authorization error
  2202  Invalid authorization information
  2300  Object pending transfer
  2301  Object not pending transfer
  2302  Object exists
  2303  Object does not exist
  2304  Object status prohibits operation
  2305  Object association prohibits operation
  2306  Parameter value policy error
  2307  Unimplemented object service
  2308  Data management policy violation
  2400  Command failed
  2500  Command failed; server closing connection
  2501  Authentication error; server closing connection
  2502  Session limit exceeded; server closing connection
```

---

### RFC 5731 — Domain Name Mapping

**URL**: https://www.rfc-editor.org/rfc/rfc5731.html  
**Judul**: Extensible Provisioning Protocol (EPP) Domain Name Mapping

#### Sections Penting

| Section  | Command/Struktur        | File Kode                              |
|----------|-------------------------|----------------------------------------|
| §3.1.1   | `<check>` domain        | `epp/domain.go`, `frames/domain.go`   |
| §3.1.2   | `<info>` domain         | `epp/domain.go`, `frames/domain.go`   |
| §3.2.1   | `<create>` domain       | `epp/domain.go`, `frames/create_domain.go` |
| §3.2.2   | `<delete>` domain       | `epp/domain.go`, `frames/domain.go`   |
| §3.2.3   | `<renew>` domain        | `epp/domain.go`, `frames/domain.go`   |
| §3.2.4   | `<transfer>` domain     | `epp/domain.go`, `frames/domain.go`   |
| §3.2.5   | `<update>` domain       | `epp/domain.go`, `frames/update_domain.go` |

#### XML Namespace

```
urn:ietf:params:xml:ns:domain-1.0
```

#### Domain Status Values

```
clientDeleteProhibited   — Client melarang delete
clientHold               — Client menangguhkan resolusi DNS
clientRenewProhibited    — Client melarang renewal
clientTransferProhibited — Client melarang transfer
clientUpdateProhibited   — Client melarang update
inactive                 — Domain tidak aktif (belum ada NS)
linked                   — Domain memiliki subordinate host
ok                       — Status normal
pendingCreate            — Pending operasi create
pendingDelete            — Pending operasi delete
pendingRenew             — Pending operasi renew
pendingRestore           — Pending operasi restore
pendingTransfer          — Pending operasi transfer
pendingUpdate            — Pending operasi update
serverDeleteProhibited   — Server melarang delete
serverHold               — Server menangguhkan resolusi DNS
serverRenewProhibited    — Server melarang renewal
serverTransferProhibited — Server melarang transfer
serverUpdateProhibited   — Server melarang update
```

---

### RFC 5732 — Host Mapping

**URL**: https://www.rfc-editor.org/rfc/rfc5732.html  
**Judul**: Extensible Provisioning Protocol (EPP) Host Mapping

#### Sections Penting

| Section  | Command/Struktur   | File Kode                              |
|----------|--------------------|----------------------------------------|
| §3.1.1   | `<check>` host     | `epp/host.go`, `frames/host.go`        |
| §3.1.2   | `<info>` host      | `epp/host.go`, `frames/host.go`        |
| §3.2.1   | `<create>` host    | `epp/host.go`, `frames/create_host.go` |
| §3.2.2   | `<delete>` host    | `epp/host.go`, `frames/host.go`        |
| §3.2.3   | `<update>` host    | `epp/host.go`, `frames/update_host.go` |

#### XML Namespace

```
urn:ietf:params:xml:ns:host-1.0
```

#### Host IP Types

```
v4 — IPv4 address (e.g., 192.0.2.1)
v6 — IPv6 address (e.g., 2001:db8::1)
```

---

### RFC 5733 — Contact Mapping

**URL**: https://www.rfc-editor.org/rfc/rfc5733.html  
**Judul**: Extensible Provisioning Protocol (EPP) Contact Mapping

#### Sections Penting

| Section  | Command/Struktur     | File Kode                                  |
|----------|----------------------|--------------------------------------------|
| §3.1.1   | `<check>` contact    | `epp/contact.go`, `frames/contact.go`      |
| §3.1.2   | `<info>` contact     | `epp/contact.go`, `frames/contact.go`      |
| §3.2.1   | `<create>` contact   | `epp/contact.go`, `frames/create_contact.go` |
| §3.2.2   | `<delete>` contact   | `epp/contact.go`, `frames/contact.go`      |
| §3.2.4   | `<transfer>` contact | `epp/contact.go`, `frames/contact.go`      |
| §3.2.5   | `<update>` contact   | `epp/contact.go`, `frames/update_contact.go` |

#### XML Namespace

```
urn:ietf:params:xml:ns:contact-1.0
```

#### PostalInfo Types

```
int — International (ASCII characters only)
loc — Local (native character set)
```

#### Contact Elemen Wajib

Per RFC 5733 §3.2.1, elemen wajib untuk create contact:
- `<id>` — Identifier contact
- `<postalInfo>` — Minimal satu (type="int")
  - `<name>` — Nama
  - `<addr>` — Alamat
    - `<city>` — Kota
    - `<cc>` — Kode negara (ISO 3166-1 alpha-2)
- `<email>` — Alamat email
- `<authInfo>` — Authorization info

---

### RFC 5734 — Transport over TCP

**URL**: https://www.rfc-editor.org/rfc/rfc5734.html  
**Judul**: Extensible Provisioning Protocol (EPP) Transport over TCP

#### Sections Penting

| Section | Topik                       | Relevansi Kode                          |
|---------|-----------------------------|-----------------------------------------|
| §2      | TCP Transport               | `epp/conn.go` — Connect()               |
| §3      | Message Format              | `epp/read.go` — ReadEPPMessage()        |
| §4      | Flow Control                | `epp/conn.go` — Send()                  |

#### Frame Format (§3)

Setiap pesan EPP dibungkus dengan 4-byte header (big-endian) yang berisi total panjang pesan (termasuk 4 byte header itu sendiri):

```
+---+---+---+---+---//---+
| Total Length  | XML Data |
+---+---+---+---+---//---+
   (4 bytes)    (variable)
```

Contoh di kode (`epp/read.go`):
```go
const MaxEPPMessageSize = 64 * 1024 // 64KB max
const MaxReadLimit     = 10 * 1024 * 1024 // 10MB absolute max
```

#### Port Default

```
TCP port 700 — Assigned by IANA untuk EPP
```

---

### RFC 5910 — DNSSEC Mapping

**URL**: https://www.rfc-editor.org/rfc/rfc5910.html  
**Judul**: Domain Name System (DNS) Security Extensions Mapping for EPP

Mendefinisikan extension EPP untuk mengelola DNSSEC key data pada domain:
- `<secDNS:dsData>` — DS record data
- `<secDNS:keyData>` — DNSKEY record data

Di library ini: `frames/dnssec.go`

#### XML Namespace

```
urn:ietf:params:xml:ns:secDNS-1.1
```

---

## XSD Schemas

Semua XSD schema tersedia di [IANA XML Registry](https://www.iana.org/assignments/xml-registry/xml-registry.xhtml).

| XSD File                                                                                   | RFC    | Namespace                                 |
|--------------------------------------------------------------------------------------------|--------|-------------------------------------------|
| [epp-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/epp-1.0.xsd)           | 5730   | `urn:ietf:params:xml:ns:epp-1.0`          |
| [eppcom-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/eppcom-1.0.xsd)     | 5730   | `urn:ietf:params:xml:ns:eppcom-1.0`       |
| [domain-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/domain-1.0.xsd)     | 5731   | `urn:ietf:params:xml:ns:domain-1.0`       |
| [host-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/host-1.0.xsd)         | 5732   | `urn:ietf:params:xml:ns:host-1.0`         |
| [contact-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/contact-1.0.xsd)   | 5733   | `urn:ietf:params:xml:ns:contact-1.0`      |
| [secDNS-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/secDNS-1.0.xsd)     | 5910   | `urn:ietf:params:xml:ns:secDNS-1.0`       |
| [secDNS-1.1.xsd](https://www.iana.org/assignments/xml-registry/schema/secDNS-1.1.xsd)     | 5910   | `urn:ietf:params:xml:ns:secDNS-1.1`       |

---

## Pemetaan RFC → Kode

### Package `epp/`

| File                  | RFC Utama     | Fungsi Utama                                      |
|-----------------------|---------------|---------------------------------------------------|
| `conn.go`             | RFC 5730, 5734| Connect, Hello, Login, Logout, Send               |
| `domain.go`           | RFC 5731      | CheckDomain, InfoDomain, CreateDomain, dll.       |
| `contact.go`          | RFC 5733      | CheckContact, InfoContact, CreateContact, dll.    |
| `host.go`             | RFC 5732      | CheckHost, InfoHost, CreateHost, dll.             |
| `poll.go`             | RFC 5730 §2.9 | Poll (dequeue messages)                           |
| `read.go`             | RFC 5734 §3   | ReadEPPMessage (frame parsing)                    |

### Package `frames/`

| File                    | RFC Utama    | Tipe                                              |
|-------------------------|--------------|---------------------------------------------------|
| `domain.go`             | RFC 5731     | DomainCheckType, DomainInfoType, dll.             |
| `create_domain.go`      | RFC 5731 §3.2.1 | DomainCreateType                               |
| `update_domain.go`      | RFC 5731 §3.2.5 | DomainUpdateType                               |
| `restore_domain.go`     | RFC 5731 + RGP | DomainRestoreType                              |
| `contact.go`            | RFC 5733     | ContactCheckType, ContactInfoType, dll.           |
| `create_contact.go`     | RFC 5733 §3.2.1 | ContactCreateType                              |
| `update_contact.go`     | RFC 5733 §3.2.5 | ContactUpdateType                              |
| `host.go`               | RFC 5732     | HostCheckType, HostInfoType, dll.                 |
| `create_host.go`        | RFC 5732 §3.2.1 | HostCreateType                                 |
| `update_host.go`        | RFC 5732 §3.2.3 | HostUpdateType                                 |
| `response.go`           | RFC 5730 §2.9 | Response, Result, TransactionID                  |
| `response_domain.go`    | RFC 5731     | DomainCheckDataType, DomainInfoDataType, dll.      |
| `response_contact.go`   | RFC 5733     | ContactCheckDataType, ContactInfoDataType, dll.   |
| `response_host.go`      | RFC 5732     | HostCheckDataType, HostInfoDataType, dll.         |
| `dnssec.go`             | RFC 5910     | SecDNS types                                     |
| `types.go`              | —            | Shared types: CheckType, Period, AuthInfo, dll.   |
| `login.go`              | RFC 5730 §2.9.1.1 | LoginType                                   |
| `logout.go`             | RFC 5730 §2.9.1.2 | LogoutType                                  |
| `poll.go`               | RFC 5730 §2.9.2.3 | PollType                                    |
| `iis.go`                | —            | IIS-specific extension types                     |

---

## Sumber Referensi Tambahan

- **IANA EPP XML Registry**: https://www.iana.org/assignments/xml-registry/
- **RFC Editor**: https://www.rfc-editor.org/rfc/
- **PANDI (Pengelola Nama Domain Indonesia)**: https://www.pandi.id/
- **EPP RFC Index di IANA**: https://www.iana.org/assignments/epp-repository/epp-repository.xhtml
