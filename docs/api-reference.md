# API Reference

Referensi lengkap semua fungsi publik pada package `epp`.

---

## Client

### `NewClient`

```go
func NewClient(opts ...ClientOption) (*Client, error)
```

Membuat instance EPP client baru. Default: `MaxRetries=3`, `RetryDelay=1s`.

---

### `Connect`

```go
func (c *Client) Connect(addr string) ([]byte, error)
```

Membuka koneksi TLS ke EPP server. Format `addr`: `"host:port"` (contoh: `"epp.pandi.id:700"`).  
Mengembalikan greeting XML dari server.

**RFC 5734 §2** — Server WAJIB mengirim greeting setelah koneksi terbuka.

---

### `Login`

```go
func (c *Client) Login(ctx context.Context, username, password string) ([]byte, error)
```

Autentikasi ke EPP server. Mengkonfigurasi namespace domain, contact, host, dan ekstensi secDNS.

**RFC 5730 §2.9.1.1**

---

### `Logout`

```go
func (c *Client) Logout(ctx context.Context) ([]byte, error)
```

Mengakhiri sesi EPP secara graceful.

**RFC 5730 §2.9.1.2**

---

### `Hello`

```go
func (c *Client) Hello(ctx context.Context) ([]byte, error)
```

Mengirim perintah `<hello>` untuk meminta greeting server. Digunakan untuk keep-alive.

**RFC 5730 §2.9.2.1**

---

### `Send`

```go
func (c *Client) Send(ctx context.Context, data []byte) ([]byte, error)
```

Mengirim raw EPP command dan menunggu respons. Menerapkan rate limiting jika dikonfigurasi.

---

### `SendWithRetry`

```go
func (c *Client) SendWithRetry(ctx context.Context, data []byte) ([]byte, error)
```

Seperti `Send` tapi dengan exponential backoff retry untuk network error sementara.

---

### `Close`

```go
func (c *Client) Close() error
```

Menutup koneksi TCP/TLS.

---

### `IsConnected`

```go
func (c *Client) IsConnected() bool
```

Mengembalikan `true` jika koneksi aktif.

---

## Domain Operations

**RFC 5731** — EPP Domain Name Mapping

### `CheckDomain`

```go
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error)
```

Mengecek ketersediaan satu atau lebih nama domain.

```go
check := &frames.DomainCheckType{
    Check: frames.DomainCheck{
        Names: []string{"example.id", "pandi.id"},
    },
}
resp, err := client.CheckDomain(ctx, check)
```

---

### `InfoDomain`

```go
func (c *Client) InfoDomain(ctx context.Context, domain *frames.DomainInfoType) ([]byte, error)
```

Mengambil informasi lengkap domain (registrant, nameserver, status, tanggal).

```go
info := &frames.DomainInfoType{
    Info: frames.DomainInfo{
        Name: frames.DomainInfoName{
            Name:  "example.id",
            Hosts: frames.DomainHostsAll,
        },
    },
}
resp, err := client.InfoDomain(ctx, info)
```

---

### `CreateDomain`

```go
func (c *Client) CreateDomain(ctx context.Context, domain *frames.DomainCreateType) ([]byte, error)
```

Mendaftarkan domain baru. Lihat [getting-started.md](./getting-started.md) untuk contoh builder pattern.

---

### `UpdateDomain`

```go
func (c *Client) UpdateDomain(ctx context.Context, domain *frames.DomainUpdateType) ([]byte, error)
```

Mengubah atribut domain (contact, nameserver, status).

---

### `RenewDomain`

```go
func (c *Client) RenewDomain(ctx context.Context, domain *frames.DomainRenewType) ([]byte, error)
```

Memperpanjang masa registrasi domain.

---

### `DeleteDomain`

```go
func (c *Client) DeleteDomain(ctx context.Context, domain *frames.DomainDeleteType) ([]byte, error)
```

Menghapus domain (biasanya masuk ke redemption period terlebih dahulu).

---

### `TransferDomain`

```go
func (c *Client) TransferDomain(ctx context.Context, domain *frames.DomainTransferTypeCommand) ([]byte, error)
```

Inisiasi/query/approve/reject/cancel transfer domain.

Field `Operation`: `"request"`, `"query"`, `"approve"`, `"reject"`, `"cancel"`.

---

### `RestoreDomain`

```go
func (c *Client) RestoreDomain(ctx context.Context, domain *frames.DomainRestoreType) ([]byte, error)
```

Memulihkan domain dari redemption period kembali ke status aktif.

---

## Contact Operations

**RFC 5733** — EPP Contact Mapping

### `CheckContact`

```go
func (c *Client) CheckContact(ctx context.Context, contact *frames.ContactCheckType) ([]byte, error)
```

### `InfoContact`

```go
func (c *Client) InfoContact(ctx context.Context, contact *frames.ContactInfoType) ([]byte, error)
```

### `CreateContact`

```go
func (c *Client) CreateContact(ctx context.Context, contact *frames.ContactCreateType) ([]byte, error)
```

### `UpdateContact`

```go
func (c *Client) UpdateContact(ctx context.Context, contact *frames.ContactUpdateType) ([]byte, error)
```

### `DeleteContact`

```go
func (c *Client) DeleteContact(ctx context.Context, contact *frames.ContactDeleteType) ([]byte, error)
```

### `TransferContact`

```go
func (c *Client) TransferContact(ctx context.Context, contact *frames.ContactTransferType) ([]byte, error)
```

---

## Host Operations

**RFC 5732** — EPP Host Mapping

### `CheckHost`

```go
func (c *Client) CheckHost(ctx context.Context, host *frames.HostCheckType) ([]byte, error)
```

### `InfoHost`

```go
func (c *Client) InfoHost(ctx context.Context, host *frames.HostInfoType) ([]byte, error)
```

### `CreateHost`

```go
func (c *Client) CreateHost(ctx context.Context, host *frames.HostCreateType) ([]byte, error)
```

### `UpdateHost`

```go
func (c *Client) UpdateHost(ctx context.Context, host *frames.HostUpdateType) ([]byte, error)
```

### `DeleteHost`

```go
func (c *Client) DeleteHost(ctx context.Context, host *frames.HostDeleteType) ([]byte, error)
```

---

## Poll Operations

**RFC 5730 §2.9.2.3**

### `Poll`

```go
func (c *Client) Poll(ctx context.Context, data *frames.Poll) ([]byte, error)
```

Mengambil atau mengakui pesan dari message queue registry.

```go
// Request pesan
poll := &frames.Poll{Op: "req"}
resp, err := client.Poll(ctx, poll)

// Acknowledge pesan (setelah membaca)
ack := &frames.Poll{Op: "ack", MsgID: "12345"}
resp, err := client.Poll(ctx, ack)
```

---

## Utility Functions

### `Encode`

```go
func Encode(data interface{}, xmlAttributes []xml.Attr) ([]byte, error)
```

Meng-encode struct EPP ke format XML dengan namespace yang benar.

### `EncodeWithTxnID`

```go
func EncodeWithTxnID(data interface{}, xmlAttributes []xml.Attr, txnID string) ([]byte, error)
```

Seperti `Encode` tapi menyuntikkan `<clTRID>` ke dalam `<command>`.

### `ClientXMLAttributes`

```go
func ClientXMLAttributes() []xml.Attr
```

Mengembalikan atribut XML standar untuk request client (namespace EPP 1.0).

---

## Rate Limiting

```go
// Konfigurasi via option
client, _ := epp.NewClient(
    epp.WithRateLimit(50.0, 5), // 50 req/sec, burst 5
)

// Set setelah client dibuat
client.SetRateLimit(100.0, 10)

// Nonaktifkan
client.SetRateLimiter(nil)

// Tunggu rate limit secara manual
err := client.WaitForRateLimit(ctx)
```

---

## Transaction ID

```go
gen := epp.NewTransactionIDGenerator("PANDI")
id := gen.Generate()
// Output: "PANDI-1711234567890-1-a3b4c5d6"
```

Format: `{prefix}-{timestamp_ms}-{counter}-{random_hex}`

---

## Interfaces

```go
// EPPClient — operasi koneksi dasar
type EPPClient interface {
    Connect(addr string) ([]byte, error)
    Close() error
    IsConnected() bool
    Login(ctx context.Context, username, password string) ([]byte, error)
    Logout(ctx context.Context) ([]byte, error)
    Send(ctx context.Context, data []byte) ([]byte, error)
    SendWithRetry(ctx context.Context, data []byte) ([]byte, error)
    Hello(ctx context.Context) ([]byte, error)
}

// FullEPPClient — semua operasi (EPPClient + Domain + Contact + Host + Poll)
type FullEPPClient interface {
    EPPClient
    DomainOperations
    ContactOperations
    HostOperations
    PollOperations
}
```

Gunakan interface ini untuk mocking dalam unit test.
