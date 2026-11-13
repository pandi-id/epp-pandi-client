# Certificate Setup

Panduan lengkap konfigurasi sertifikat TLS untuk koneksi EPP ke server PANDI.

---

## Gambaran Umum

EPP menggunakan mutual TLS (mTLS) — baik client maupun server saling memverifikasi identitas menggunakan sertifikat X.509. Library ini menggunakan **TLS 1.2 minimum** (`tls.VersionTLS12`, sesuai RFC 5734 §9 dan persyaratan ICANN); set `tls.Config.MinVersion = tls.VersionTLS13` lewat `WithTLSConfig` bila ingin memaksa 1.3.

### Yang Diperlukan

| File           | Deskripsi                                                     |
|----------------|---------------------------------------------------------------|
| `cert.pem`     | Sertifikat client Anda (boleh berisi intermediate certificate)|
| `key.pem`      | Private key yang berpasangan dengan `cert.pem`               |
| CA cert        | Opsional — jika server menggunakan CA privat/internal        |

---

## Mendapatkan Sertifikat

Sertifikat client EPP diterbitkan oleh operator registry (PANDI). Proses umumnya:

1. Buat Certificate Signing Request (CSR)
2. Kirimkan CSR ke PANDI melalui portal registrar
3. Terima `cert.pem` dan `key.pem` dari PANDI
4. Tes koneksi di environment sandbox terlebih dahulu

---

## Format File Sertifikat

### `cert.pem`

```
-----BEGIN CERTIFICATE-----
[Sertifikat client Anda — base64 encoded]
-----END CERTIFICATE-----
-----BEGIN CERTIFICATE-----
[Intermediate certificate jika diperlukan]
-----END CERTIFICATE-----
```

> **Penting**: Jangan sertakan Root CA di file `cert.pem`. Hanya client cert dan intermediate cert.

### `key.pem`

```
-----BEGIN PRIVATE KEY-----
[Private key — base64 encoded]
-----END PRIVATE KEY-----
```

Atau untuk RSA:

```
-----BEGIN RSA PRIVATE KEY-----
[RSA private key — base64 encoded]
-----END RSA PRIVATE KEY-----
```

---

## Konfigurasi via `.env`

Buat file `.env` di root project (salin dari `.env.example`):

```bash
cp .env.example .env
```

Isi konfigurasi:

```bash
# EPP Server
EPP_HOST=epp-sandbox.pandi.id
EPP_PORT=700

# Credentials
EPP_USERNAME=your-registrar-username
EPP_PASSWORD=your-password

# TLS Certificates
EPP_CERT_PATH=ssl-certs/client.crt
EPP_KEY_PATH=ssl-certs/client.key

# Keamanan (false untuk produksi, true hanya untuk testing)
EPP_INSECURE_SKIP_VERIFY=false
```

> **Jangan commit `.env`** ke version control. File ini sudah ada di `.gitignore`.

---

## Konfigurasi via Code

### Opsi 1: File Statis (Sederhana)

```go
import (
    "crypto/tls"
    "github.com/al0fayz/epp-pandi-client/epp"
)

cert, err := tls.LoadX509KeyPair("ssl-certs/client.crt", "ssl-certs/client.key")
if err != nil {
    log.Fatalf("Gagal load sertifikat: %v", err)
}

tlsConfig := &tls.Config{
    Certificates: []tls.Certificate{cert},
    MinVersion:   tls.VersionTLS13,
}

client, err := epp.NewClient(
    epp.WithTLSConfig(tlsConfig),
)
```

### Opsi 2: `WithStaticCertificate` (Rekomendasi untuk File Tetap)

```go
client, err := epp.NewClient(
    epp.WithStaticCertificate("ssl-certs/client.crt", "ssl-certs/client.key"),
)
```

### Opsi 3: `WithCertificateLoader` (Untuk Rotasi Sertifikat)

Gunakan ini jika sertifikat dapat diperbarui tanpa restart aplikasi:

```go
loader, err := epp.NewCertificateLoader("ssl-certs/client.crt", "ssl-certs/client.key")
if err != nil {
    log.Fatalf("Gagal membuat certificate loader: %v", err)
}

client, err := epp.NewClient(
    epp.WithCertificateLoader(loader),
)
```

Perbarui sertifikat tanpa restart:

```go
// Ganti file cert.pem dan key.pem, kemudian:
err := loader.Reload()
if err != nil {
    log.Printf("Gagal reload sertifikat: %v", err)
}
// Koneksi baru akan menggunakan sertifikat yang baru
```

### Opsi 4: Skip Verifikasi Server (Hanya untuk Testing)

```go
client, err := epp.NewClient(
    epp.WithStaticCertificate("cert.pem", "key.pem"),
    epp.WithInsecureSkipVerify(true), // ⚠️ Hanya untuk development!
)
```

> **Peringatan**: `InsecureSkipVerify(true)` menonaktifkan verifikasi sertifikat server. Enkripsi TLS tetap aktif, tetapi Anda tidak dapat memverifikasi identitas server. Gunakan ini **hanya** di lingkungan testing dengan sertifikat self-signed.

---

## Masalah Umum & Solusi

### 1. `certificate is not trusted` / `x509: unknown authority`

**Penyebab**: Server EPP menggunakan CA privat yang tidak ada di trust store sistem.

**Solusi A** — Untuk testing, aktifkan `InsecureSkipVerify`:
```bash
# .env
EPP_INSECURE_SKIP_VERIFY=true
```

**Solusi B** — Untuk produksi, tambahkan CA sertifikat server ke trust store:
```go
import (
    "crypto/tls"
    "crypto/x509"
    "os"
)

caCert, err := os.ReadFile("server-ca.pem")
if err != nil {
    log.Fatal(err)
}

caCertPool := x509.NewCertPool()
caCertPool.AppendCertsFromPEM(caCert)

tlsConfig := &tls.Config{
    Certificates: []tls.Certificate{clientCert},
    RootCAs:      caCertPool,
    MinVersion:   tls.VersionTLS13,
}

client, err := epp.NewClient(epp.WithTLSConfig(tlsConfig))
```

### 2. `tls: failed to find any PEM data`

**Penyebab**: File sertifikat tidak ditemukan atau path salah.

**Solusi**:
```bash
# Verifikasi file ada
ls -la ssl-certs/

# Verifikasi format PEM valid
openssl x509 -in ssl-certs/client.crt -text -noout
openssl rsa -in ssl-certs/client.key -check
```

### 3. `tls: private key does not match public key`

**Penyebab**: `cert.pem` dan `key.pem` tidak berpasangan.

**Solusi**:
```bash
# Bandingkan modulus — harus sama
openssl x509 -noout -modulus -in cert.pem | openssl md5
openssl rsa  -noout -modulus -in key.pem  | openssl md5
```

### 4. `tls: certificate has expired`

**Penyebab**: Sertifikat sudah melewati tanggal kadaluarsa.

**Solusi**:
```bash
# Cek tanggal kadaluarsa
openssl x509 -noout -dates -in cert.pem
```
Hubungi PANDI untuk memperbarui sertifikat.

### 5. `x509: certificate is valid for ..., not epp-sandbox.pandi.id`

**Penyebab**: Hostname server tidak cocok dengan Subject Alternative Name (SAN) di sertifikat server.

**Solusi**:
```bash
# Cek SAN di sertifikat server
openssl s_client -connect epp-sandbox.pandi.id:700 2>/dev/null | \
  openssl x509 -noout -text | grep -A2 "Subject Alternative Name"
```

Pastikan hostname di kode (`EPP_HOST`) sama persis dengan yang ada di sertifikat server. Jika tidak bisa diperbaiki, gunakan `InsecureSkipVerify` sebagai workaround sementara.

---

## Validasi Sertifikat

Gunakan fungsi bawaan di package `examples`:

```go
// Cek apakah sertifikat bisa di-load
err := examples.ValidateCertificates()
if err != nil {
    log.Printf("Sertifikat bermasalah: %v", err)
}

// Test koneksi lengkap (connect + login)
err = examples.ExampleSecureLogin()
if err != nil {
    log.Printf("Koneksi gagal: %v", err)
}
```

---

## Penempatan File Sertifikat

Struktur direktori yang direkomendasikan:

```
epp-pandi-client/
├── ssl-certs/          ← Direktori khusus sertifikat
│   ├── client.crt      ← Sertifikat client
│   └── client.key      ← Private key
├── .env                ← Konfigurasi (jangan commit!)
├── .gitignore          ← ssl-certs/ dan .env sudah dikecualikan
└── ...
```

Pastikan direktori dan file sertifikat terlindungi:

```bash
# Batasi akses ke file key
chmod 600 ssl-certs/client.key
chmod 644 ssl-certs/client.crt
```

---

## Keamanan

| Aspek                   | Rekomendasi                                              |
|-------------------------|----------------------------------------------------------|
| Versi TLS               | TLS 1.2 minimum (default library; bisa dinaikkan ke 1.3) |
| Private key             | Jangan pernah commit ke git                              |
| `InsecureSkipVerify`    | Hanya untuk development/testing, tidak pernah produksi  |
| Rotasi sertifikat       | Gunakan `CertificateLoader` untuk zero-downtime rotation |
| Penyimpanan key         | Pertimbangkan hardware security module (HSM) untuk produksi |

### Mengapa `InsecureSkipVerify` Relatif Aman di EPP

EPP adalah protokol yang digunakan di jaringan terkontrol (VPN, private network). Meski `InsecureSkipVerify` menonaktifkan verifikasi server, masih ada:
- ✅ Enkripsi TLS penuh
- ✅ Autentikasi client via client certificate (mutual TLS)
- ✅ Integritas data

Namun, tanpa verifikasi server, Anda rentan terhadap man-in-the-middle attack. Selalu gunakan verifikasi server di lingkungan produksi.
