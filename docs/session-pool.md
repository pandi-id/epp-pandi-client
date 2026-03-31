# Session Pool

Dokumentasi penggunaan `SessionPool` untuk manajemen koneksi EPP yang efisien dan concurrent.

---

## Mengapa Session Pool?

Setiap operasi EPP memerlukan koneksi TLS yang aktif dan sesi login yang valid. Membuat koneksi baru untuk setiap request sangat mahal karena:

- TLS handshake membutuhkan waktu (~100-300ms)
- Login EPP memerlukan round-trip ke server
- EPP server umumnya membatasi jumlah koneksi bersamaan

`SessionPool` mengelola sekumpulan koneksi yang sudah ter-login dan siap digunakan, sehingga request bisa langsung dilayani tanpa overhead koneksi.

---

## Konfigurasi

### `PoolConfig`

```go
type PoolConfig struct {
    MinSessions     int               // Minimum koneksi yang selalu dijaga aktif
    MaxSessions     int               // Maksimum koneksi bersamaan
    MaxIdleTime     time.Duration     // Maksimum idle sebelum koneksi ditutup
    AcquireTimeout  time.Duration     // Timeout saat menunggu koneksi tersedia
    HealthCheckFunc func(*Client) bool // Fungsi validasi koneksi (opsional)
}
```

| Field             | Default        | Keterangan                                         |
|-------------------|----------------|-----------------------------------------------------|
| `MinSessions`     | 1              | Koneksi ini dibuat saat pool diinisialisasi         |
| `MaxSessions`     | 10             | Pool tidak akan melampaui batas ini                 |
| `MaxIdleTime`     | 10 menit       | Koneksi idle lebih lama akan ditutup saat release   |
| `AcquireTimeout`  | 30 detik       | `ErrPoolTimeout` dikembalikan jika terlampaui       |
| `HealthCheckFunc` | `nil`          | Jika diisi, dijalankan sebelum session dikembalikan |

### Error Variables

```go
var (
    ErrPoolClosed    = errors.New("session pool is closed")
    ErrPoolExhausted = errors.New("session pool exhausted")
    ErrPoolTimeout   = errors.New("timed out waiting for session")
)
```

---

## Membuat Pool

```go
import (
    "time"
    "github.com/al0fayz/epp-pandi-client/epp"
)

config := epp.PoolConfig{
    MinSessions:    2,
    MaxSessions:    10,
    MaxIdleTime:    5 * time.Minute,
    AcquireTimeout: 30 * time.Second,
}

pool, err := epp.NewSessionPool(
    "epp-sandbox.pandi.id:700",  // alamat server
    "username",                   // username EPP
    "password",                   // password EPP
    config,
    epp.WithInsecureSkipVerify(true), // ClientOption tambahan (opsional)
)
if err != nil {
    log.Fatalf("Gagal membuat pool: %v", err)
}
defer pool.Close()
```

`NewSessionPool` akan langsung membuat `MinSessions` koneksi saat dipanggil. Jika salah satu gagal, pool langsung ditutup dan error dikembalikan.

---

## Menggunakan Pool

### Pola Dasar: Acquire → Gunakan → Release

```go
ctx := context.Background()

// 1. Ambil session dari pool
session, err := pool.Acquire(ctx)
if err != nil {
    // ErrPoolClosed  — pool sudah ditutup
    // ErrPoolTimeout — tidak ada session tersedia dalam AcquireTimeout
    log.Printf("Gagal acquire session: %v", err)
    return
}

// 2. SELALU release setelah selesai (gunakan defer)
defer session.Release()

// 3. Gunakan Client dari session
response, err := session.Client.CheckDomain(ctx, &frames.DomainCheckType{
    Check: frames.DomainCheck{
        Names: []string{"example.id"},
    },
})
```

> **Penting**: Selalu panggil `Release()` setelah selesai, idealnya dengan `defer`. Session yang tidak di-release akan menyebabkan pool kehabisan koneksi.

---

## Health Check

Gunakan `HealthCheckFunc` untuk memvalidasi koneksi sebelum digunakan:

```go
config := epp.PoolConfig{
    MinSessions: 2,
    MaxSessions: 10,
    HealthCheckFunc: func(client *epp.Client) bool {
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        // Kirim Hello untuk cek koneksi masih hidup
        _, err := client.Hello(ctx)
        return err == nil
    },
}
```

Jika `HealthCheckFunc` mengembalikan `false`, koneksi tersebut ditutup dan pool mencoba mendapatkan koneksi lain atau membuat koneksi baru.

---

## Statistik Pool

```go
type PoolStats struct {
    Active   int  // Total koneksi aktif (in-use + idle)
    Idle     int  // Koneksi yang tersedia di pool (tidak sedang digunakan)
    MaxSize  int  // Nilai MaxSessions dari konfigurasi
    IsClosed bool // Apakah pool sudah ditutup
}

stats := pool.Stats()
fmt.Printf("Active: %d, Idle: %d, MaxSize: %d\n",
    stats.Active, stats.Idle, stats.MaxSize)
```

---

## Menutup Pool

```go
// Close() menutup semua koneksi dan logout dari semua session
err := pool.Close()
```

Setelah `Close()` dipanggil:
- `Acquire()` akan mengembalikan `ErrPoolClosed`
- `Release()` akan menutup session tersebut (tidak dikembalikan ke pool)

---

## Contoh Lengkap: Concurrent Domain Checks

```go
package main

import (
    "context"
    "fmt"
    "log"
    "sync"
    "time"

    "github.com/al0fayz/epp-pandi-client/epp"
    "github.com/al0fayz/epp-pandi-client/frames"
)

func main() {
    // Buat pool
    pool, err := epp.NewSessionPool(
        "epp-sandbox.pandi.id:700",
        "username",
        "password",
        epp.PoolConfig{
            MinSessions:    3,
            MaxSessions:    10,
            MaxIdleTime:    5 * time.Minute,
            AcquireTimeout: 30 * time.Second,
        },
        epp.WithInsecureSkipVerify(true),
    )
    if err != nil {
        log.Fatalf("Gagal membuat pool: %v", err)
    }
    defer pool.Close()

    // Check banyak domain secara concurrent
    domains := []string{
        "domain1.id", "domain2.id", "domain3.id",
        "domain4.id", "domain5.id",
    }

    var wg sync.WaitGroup
    results := make(chan string, len(domains))

    for _, domain := range domains {
        wg.Add(1)
        go func(d string) {
            defer wg.Done()

            // Acquire session
            session, err := pool.Acquire(context.Background())
            if err != nil {
                results <- fmt.Sprintf("%s: error acquiring session: %v", d, err)
                return
            }
            defer session.Release()

            // Check domain
            checkFrame := &frames.DomainCheckType{
                Check: frames.DomainCheck{Names: []string{d}},
            }
            respBytes, err := session.Client.CheckDomain(context.Background(), checkFrame)
            if err != nil {
                results <- fmt.Sprintf("%s: check error: %v", d, err)
                return
            }

            results <- fmt.Sprintf("%s: checked (%d bytes)", d, len(respBytes))
        }(domain)
    }

    // Tunggu semua goroutine selesai
    go func() {
        wg.Wait()
        close(results)
    }()

    // Print hasil
    for result := range results {
        fmt.Println(result)
    }

    // Print statistik akhir
    stats := pool.Stats()
    fmt.Printf("\nPool Stats — Active: %d, Idle: %d\n", stats.Active, stats.Idle)
}
```

---

## Panduan Sizing Pool

### Rumus Dasar

```
MaxSessions ≈ ConcurrentWorkers × AverageDurationPerRequest / AverageServerResponseTime
```

### Rekomendasi Praktis

| Beban                        | MinSessions | MaxSessions | MaxIdleTime |
|------------------------------|-------------|-------------|-------------|
| Development / Testing        | 1–2         | 3–5         | 10 menit    |
| Produksi ringan (< 50 req/s) | 2–3         | 5–10        | 5 menit     |
| Produksi sedang (50–100 req/s)| 3–5        | 10–15       | 5 menit     |
| Produksi berat (> 100 req/s) | 5–10        | 15–30       | 3 menit     |

### Catatan

- **MinSessions terlalu besar**: Koneksi idle tetap terbuka dan mengonsumsi resource server
- **MaxSessions terlalu kecil**: Frequent timeout saat load tinggi
- **MaxIdleTime terlalu panjang**: Server bisa menutup koneksi idle sebelum pool mendeteksinya — gunakan `HealthCheckFunc`
- **MaxIdleTime terlalu pendek**: Pool sering membuat koneksi baru, kehilangan manfaat pooling

---

## Perbandingan: Tanpa Pool vs Dengan Pool

```
Tanpa Pool (setiap request):
  TLS handshake:   ~150ms
  EPP login:       ~80ms
  Domain check:    ~30ms
  Total:           ~260ms/request

Dengan Pool (koneksi sudah siap):
  Domain check:    ~30ms
  Total:           ~30ms/request
```

Pool memberikan peningkatan throughput ~8x untuk operasi ringan seperti domain check.
