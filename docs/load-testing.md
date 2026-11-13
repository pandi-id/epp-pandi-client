# Load Testing & Benchmarking

Panduan penggunaan alat load testing bawaan library untuk mengukur performa EPP server.

---

## Gambaran Umum

Library ini menyediakan tiga skenario load testing di package `examples/`:

| File                            | Skenario                                           |
|---------------------------------|-----------------------------------------------------|
| `examples/benchmark_load.go`    | Load testing dasar dengan multiple concurrent client |
| `examples/benchmark_pool.go`    | Load testing menggunakan session pooling            |
| `examples/benchmark_ratelimit.go` | Perbandingan konfigurasi rate limiting           |

---

## Konfigurasi Benchmark Dasar

### `BenchmarkConfig`

```go
type BenchmarkConfig struct {
    ConcurrentClients int           // Jumlah client bersamaan
    RequestsPerClient int           // Jumlah request per client
    RateLimit         float64       // Request per detik (0 = tidak terbatas)
    Operation         string        // "check", "info", atau "hello"
    Domain            string        // Domain target operasi
    Timeout           time.Duration // Timeout keseluruhan test
}
```

### Preset Siap Pakai

```go
// Light: 5 client × 10 request = 50 total request
examples.BenchmarkCheckDomainLight()

// Medium: 10 client × 20 request = 200 total request
examples.BenchmarkCheckDomainMedium()

// Heavy: 20 client × 50 request = 1000 total request
examples.BenchmarkCheckDomainHeavy()
```

### Custom Configuration

```go
config := examples.BenchmarkConfig{
    ConcurrentClients: 15,
    RequestsPerClient: 30,
    RateLimit:         75.0,   // 75 request/detik
    Operation:         "check",
    Domain:            "example.id",
    Timeout:           30 * time.Second,
}
result, err := examples.RunLoadTest(config)
```

---

## Load Test dengan Session Pool

### `PoolBenchmarkConfig`

```go
type PoolBenchmarkConfig struct {
    MinSessions       int           // Minimum session di pool
    MaxSessions       int           // Maksimum session di pool
    MaxIdleTime       time.Duration // Idle timeout per session
    ConcurrentWorkers int           // Worker goroutine bersamaan
    RequestsPerWorker int           // Request per worker
    RateLimit         float64       // Request per detik
    Operation         string        // "check", "info", atau "hello"
    Domain            string        // Domain target
    Timeout           time.Duration // Timeout keseluruhan test
}
```

### Preset Session Pool

```go
// Light: Pool 2-5, 10 worker × 10 request
examples.BenchmarkPoolCheckDomainLight()

// Medium: Pool 3-10, 20 worker × 20 request
examples.BenchmarkPoolCheckDomainMedium()

// Heavy: Pool 5-20, 50 worker × 20 request
examples.BenchmarkPoolCheckDomainHeavy()
```

### Custom Pool Configuration

```go
poolConfig := examples.PoolBenchmarkConfig{
    MinSessions:       3,
    MaxSessions:       12,
    MaxIdleTime:       5 * time.Minute,
    ConcurrentWorkers: 25,
    RequestsPerWorker: 40,
    RateLimit:         80.0,
    Operation:         "check",
    Domain:            "example.id",
    Timeout:           60 * time.Second,
}
poolResult, err := examples.RunPoolLoadTest(poolConfig)
```

---

## Perbandingan Rate Limit

Menjalankan workload yang identik dengan berbagai konfigurasi rate limit:

```go
// Secara otomatis menguji: 10, 50, 100, 200 req/detik
examples.CompareRateLimits()
```

Ini berguna untuk menemukan batas optimal rate limit tanpa melebihi kapasitas EPP server.

---

## Operasi yang Didukung

| Operasi  | Beban        | Kapan Digunakan                               |
|----------|--------------|-----------------------------------------------|
| `check`  | Ringan       | Load testing utama — tidak mengubah data     |
| `info`   | Sedang       | Uji performa query domain yang lebih lengkap |
| `hello`  | Sangat ringan| Uji koneksi dan latency dasar                |

> **Rekomendasi**: Selalu gunakan `check` untuk load testing karena tidak ada efek samping pada data registry.

---

## Membaca Hasil

Contoh output:

```
=== Load Test Results ===
Total Requests:      200
Successful:          198 (99.00%)
Failed:              2   (1.00%)

Performance Metrics:
Total Duration:      12.5s
Requests/sec:        16.0
Min Latency:         45ms
Max Latency:         780ms
Avg Latency:         125ms
```

### Interpretasi Metrik

| Metrik           | Target Sehat          | Tanda Masalah                    |
|------------------|-----------------------|----------------------------------|
| Success Rate     | > 95%                 | < 90% — server overload atau config salah |
| Avg Latency      | < 200ms (untuk check) | > 500ms — server lambat atau jaringan bermasalah |
| Max Latency      | < 2x Avg Latency      | Max >> Avg — ada spike / throttling |
| Throughput (rps) | Mendekati rate limit  | Jauh di bawah limit — bottleneck di client |

### Metrik Pool Stats

```
Pool Stats:
Active Sessions: 8
Idle Sessions:   2
Pool Exhausted:  0 times
```

- **High Idle Count**: Pool berukuran terlalu besar, kurangi `MaxSessions`
- **Pool Exhausted > 0**: Pool terlalu kecil untuk beban ini, naikkan `MaxSessions`
- **Active ≈ MaxSessions**: Pool berjalan di kapasitas penuh — normal untuk heavy load

---

## Menjalankan Load Test

### Via `examples/cmd/epp-client/main.go`

Edit `examples/cmd/epp-client/main.go` dan uncomment fungsi benchmark yang diinginkan:

```go
func main() {
    // Uncomment salah satu:
    examples.BenchmarkCheckDomainMedium()
    // examples.BenchmarkPoolCheckDomainMedium()
    // examples.CompareRateLimits()
}
```

Kemudian jalankan:

```bash
go run ./examples/cmd/epp-client/main.go
```

### Go Benchmark Test (`epp/benchmark_test.go`)

Library juga menyertakan benchmark test standar Go:

```bash
# Jalankan semua benchmark
go test -bench=. ./epp/...

# Jalankan benchmark spesifik dengan memori stats
go test -bench=BenchmarkDomainCheck -benchmem ./epp/...

# Jalankan dengan durasi lebih lama untuk hasil lebih akurat
go test -bench=. -benchtime=30s ./epp/...
```

---

## Panduan Rate Limiting

### Rekomendasi Berdasarkan Lingkungan

| Lingkungan                      | Rate Limit    | Session Pool       |
|---------------------------------|---------------|--------------------|
| Development / Testing lokal     | 10–20 rps     | 1–3 session        |
| Sandbox registry                | 20–50 rps     | 2–5 session        |
| Produksi (beban ringan)         | 50 rps        | 3–8 session        |
| Produksi (beban sedang)         | 100 rps       | 5–15 session       |
| Produksi (beban berat)          | 200+ rps      | 10–30 session      |

### Cara Menggunakan Rate Limiter

```go
import "github.com/al0fayz/epp-pandi-client/epp"

client, err := epp.NewClient(
    epp.WithRateLimit(50.0), // 50 request per detik
)
```

Atau set setelah client dibuat:

```go
client.SetRateLimit(100.0)
```

---

## Panduan Kapasitas Server

### Tanda-tanda Server Overload

- Success rate menurun drastis (< 90%)
- Error code `2500` (Command failed) atau `2501` (Command failed; server closing connection)
- Koneksi ditolak atau timeout
- Latency naik drastis (> 3× normal)

### Strategi Pendekatan

1. **Mulai dari light preset** — pastikan semua berjalan normal
2. **Naikkan bertahap** — tambah 50% load setiap iterasi
3. **Pantau server** — CPU, memory, active connections
4. **Temukan breaking point** — catat di mana error rate mulai naik
5. **Set limit 70% dari breaking point** — batas aman produksi

---

## Catatan Penting

> ⚠️ **Koordinasikan dengan operator registry** sebelum melakukan load testing skala besar di server produksi atau sandbox bersama. EPP server umumnya memiliki rate limit server-side yang berbeda per registrar.

- Lakukan load test di luar jam sibuk
- Pantau resource server (bukan hanya sisi client)
- Catat semua hasil untuk perbandingan historis
- Jangan biarkan pool kehabisan koneksi di produksi — selalu ada buffer
