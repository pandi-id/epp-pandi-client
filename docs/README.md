# EPP PANDI Client — Documentation

EPP (Extensible Provisioning Protocol) client library for Go, dirancang khusus untuk PANDI (Pengelola Nama Domain Internet Indonesia). Mengimplementasikan spesifikasi RFC 5730–5734 untuk operasi domain registry.

---

## Daftar Dokumentasi

| File | Deskripsi |
|------|-----------|
| [getting-started.md](./getting-started.md) | Instalasi, konfigurasi, dan koneksi pertama |
| [api-reference.md](./api-reference.md) | Referensi lengkap semua fungsi & tipe data |
| [xml-frames.md](./xml-frames.md) | Struktur XML frame untuk setiap perintah EPP |
| [session-pool.md](./session-pool.md) | Penggunaan session pool dan konfigurasinya |
| [load-testing.md](./load-testing.md) | Panduan load testing dan benchmarking |
| [certificate-setup.md](./certificate-setup.md) | Setup sertifikat TLS untuk koneksi EPP |
| [rfc-reference.md](./rfc-reference.md) | Referensi RFC yang digunakan |

---

## Arsitektur

```
epp-pandi-client/
├── epp/           # Core library — import ini di project Anda
│   ├── conn.go        # TLS connection, Send, Login, Logout, Hello
│   ├── domain.go      # Operasi domain (check, info, create, update, ...)
│   ├── contact.go     # Operasi contact
│   ├── host.go        # Operasi host (nameserver)
│   ├── poll.go        # Message queue polling
│   ├── pool.go        # Session pool management
│   ├── builder.go     # Builder pattern untuk domain creation
│   ├── options.go     # Functional options (NewClient, WithXxx)
│   ├── interfaces.go  # Interface definitions
│   ├── transaction.go # Transaction ID generator
│   ├── ratelimit.go   # Rate limiting
│   ├── certloader.go  # Dynamic certificate loading
│   ├── keepalive.go   # Keep-alive manager
│   ├── shutdown.go    # Graceful shutdown manager
│   ├── read.go        # EPP frame reader (4-byte header)
│   ├── utils.go       # XML encode/decode utilities
│   └── command.go     # Internal command dispatcher
├── frames/        # XML data structures (RFC types)
├── examples/      # Contoh penggunaan
├── test/          # Integration & decode tests
└── testdata/      # Golden XML files
```
