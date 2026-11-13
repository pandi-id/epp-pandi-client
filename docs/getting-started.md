# Getting Started

## Prasyarat

- Go 1.21+
- Sertifikat TLS dari PANDI (atau self-signed untuk development)
- Akses ke EPP server PANDI

## Instalasi

```bash
go get github.com/al0fayz/epp-pandi-client
```

## Konfigurasi Environment

Buat file `.env` di root project:

```bash
cp .env.example .env
```

Isi `.env`:

```env
EPP_HOST=epp-sandbox.pandi.id
EPP_PORT=700

EPP_USERNAME=your-username
EPP_PASSWORD=your-password

EPP_CERT_PATH=ssl-certs/client.crt
EPP_KEY_PATH=ssl-certs/client.key

# true hanya untuk development/testing dengan self-signed cert
EPP_INSECURE_SKIP_VERIFY=false
```

## Koneksi Dasar

```go
package main

import (
    "context"
    "log"

    "github.com/al0fayz/epp-pandi-client/epp"
)

func main() {
    // 1. Buat client dengan sertifikat
    client, err := epp.NewClient(
        epp.WithStaticCertificate("ssl-certs/client.crt", "ssl-certs/client.key"),
        epp.WithInsecureSkipVerify(true), // hanya untuk testing
    )
    if err != nil {
        log.Fatal(err)
    }

    // 2. Connect ke server EPP (menerima greeting)
    greeting, err := client.Connect("epp-sandbox.pandi.id:700")
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Greeting: %s", greeting)

    // 3. Login
    ctx := context.Background()
    resp, err := client.Login(ctx, "username", "password")
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Login response: %s", resp)

    // 4. Operasi EPP ...

    // 5. Logout & close
    client.Logout(ctx)
    client.Close()
}
```

## Opsi Client

| Option | Deskripsi |
|--------|-----------|
| `WithStaticCertificate(cert, key)` | Load sertifikat statis dari file |
| `WithCertificateLoader(cert, key)` | Load sertifikat dinamis (hot-reload) |
| `WithTLSConfig(config)` | Set konfigurasi TLS kustom |
| `WithInsecureSkipVerify(bool)` | Skip verifikasi sertifikat server |
| `WithRetry(max, delay)` | Retry otomatis dengan exponential backoff |
| `WithRateLimit(rps, burst)` | Rate limiting (request per second) |
| `WithTransactionID(prefix)` | Auto-generate transaction ID |

## Contoh Lengkap

### Check Domain

```go
import "github.com/al0fayz/epp-pandi-client/frames"

check := &frames.DomainCheckType{
    Check: frames.DomainCheck{
        Names: []string{"example.id", "pandi.id"},
    },
}

resp, err := client.CheckDomain(ctx, check)
```

### Create Domain (Builder Pattern)

```go
domainCreate := epp.NewDomainCreateBuilder("example.id").
    WithPeriod(1, "y").
    WithNameservers("ns1.example.id", "ns2.example.id").
    WithRegistrant("CONTACT-001").
    WithContact("admin", "CONTACT-002").
    WithContact("tech", "CONTACT-003").
    WithAuthInfo("secretpassword").
    Build()

resp, err := client.CreateDomain(ctx, domainCreate)
```

### Create Domain (Manual)

```go
domainCreate := &frames.DomainCreateType{
    Create: frames.DomainCreate{
        Name: "example.id",
        Period: &frames.Period{Value: 1, Unit: "y"},
        NameServer: &frames.NameServer{
            HostObject: []string{"ns1.example.id", "ns2.example.id"},
        },
        Registrant: "CONTACT-001",
        Contacts: []frames.Contact{
            {Type: "admin", Name: "CONTACT-002"},
            {Type: "tech",  Name: "CONTACT-003"},
        },
        AuthInfo: &frames.AuthInfo{Password: "secretpassword"},
    },
}

resp, err := client.CreateDomain(ctx, domainCreate)
```

## Keep-Alive

```go
// Kirim hello setiap 5 menit agar koneksi tidak timeout
ka := epp.NewKeepAliveManager(client, 5*time.Minute)
ka.Start(ctx)
defer ka.Stop()
```

## Graceful Shutdown

```go
sm := epp.NewShutdownManager(client)
sm.HandleSignals() // menangkap SIGINT/SIGTERM

// Tunggu shutdown
<-sm.Done()
```
