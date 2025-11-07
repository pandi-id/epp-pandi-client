
# Client Epp
- InsecureSkipVerify: true maka ssl certificate server tidak akan di validasi di sisi client. jika bernilai false client harus menambahkan public.pem server di RootCA di TlsConfig
- jika server menganggap client tidak membawa ssl maka:
  - client certificate tidak di load ke TLSConfig{}
  - certificate chain tidak sesuai dengan CA yang di server atau certificate tidak di load di server tls, saat epp server initialisasi TLS connection di perlu juga me load ssl client yang di perbolehkan connect


# FLow
siap! berikut **flow penyimpanan session antara Proxy ↔︎ EPP Service (Nomulus)** dalam dua diagram: urutan (sequence) & state.

# Sequence diagram (end-to-end)

```mermaid
sequenceDiagram
    autonumber
    participant C as Registrar EPP Client
    participant P as EPP Proxy (TCP<->HTTP)
    participant N as Nomulus EPP HTTP Service
    participant A as Auth/Session Layer

    Note over C,P: 1) TCP/TLS connect ke Proxy (port 700)
    C->>P: Open TLS + EPP greeting
    P->>C: EPP <greeting/>

    Note over P,N: 2) Proxy kirim EPP XML via HTTP ke Nomulus
    C->>P: <login> (EPP XML)
    P->>N: HTTP POST /epp\nBody: <login/>\n(Headers: X-Conn-Id, ...)
    N->>A: Validasi kredensial registrar
    A-->>N: OK → buat SessionToken (e.g., Epp-Session=abc123)
    N-->>P: 200 OK\nHeaders: Epp-Session: abc123
    P->>P: Simpan mapping: ConnId → "abc123"
    P-->>C: <login> success

    Note over C,P,N: 3) Command selama sesi aktif
    C->>P: <check>/<create>/... (EPP)
    P->>N: POST /epp\nHeaders: Epp-Session: abc123\nBody: <check/>
    N->>A: Muat session "abc123" → build SessionContext
    A-->>N: Authorized
    N-->>P: 200 OK (EPP response)
    P-->>C: <resData>...

    Note over C,P,N: 4) Logout atau putus koneksi
    C->>P: <logout/>
    P->>N: POST /epp (Epp-Session: abc123) <logout/>
    N->>A: Invalidasi session "abc123"
    N-->>P: 200 OK (logged out)
    P->>P: Hapus mapping ConnId → token
    P-->>C: <logout> success

    Note over P,A: 5) Idle/Disconnect timeout
    C-x P: Koneksi putus/idle
    P->>P: Cleanup mapping jika masih ada
    A->>A: Session expiry (TTL policy)
```

# State diagram – sisi Proxy

```mermaid
stateDiagram-v2
    [*] --> NoConn
    NoConn --> TcpTlsEstablished: TLS handshake OK
    TcpTlsEstablished --> SessionPending: recv <login/>
    SessionPending --> SessionActive: recv 200 OK + Header Epp-Session
    SessionActive --> SessionActive: EPP cmd → forward w/ Epp-Session
    SessionActive --> LoggedOut: recv <logout/> OK → drop token mapping
    SessionActive --> Disconnected: TCP close/idle → drop token mapping
    LoggedOut --> NoConn
    Disconnected --> NoConn
```

# State diagram – sisi Nomulus

```mermaid
stateDiagram-v2
    [*] --> StatelessRequest
    StatelessRequest --> LoginProcessing: HTTP /epp with <login/>
    LoginProcessing --> SessionIssued: creds valid → issue Epp-Session
    StatelessRequest --> SessionLookup: HTTP /epp with Epp-Session
    SessionLookup --> Authorized: session valid → build SessionContext
    Authorized --> StatelessRequest: respond
    SessionIssued --> StatelessRequest
    SessionLookup --> Unauthorized: token invalid/expired
    Unauthorized --> StatelessRequest
    Authorized --> SessionTerminated: <logout/> → invalidate session
    SessionTerminated --> StatelessRequest
```

## Catatan implementasi penting

* **Token sesi disimpan oleh Proxy** (di-mapping ke koneksi/registrar) dan **dikirim ulang** ke Nomulus via header **`Epp-Session`** di setiap request HTTP berikutnya.
* **Nomulus stateless per request**, tapi mengenali sesi dengan **lookup `Epp-Session`** untuk membangun **SessionContext** (registrar, privileges, options).
* **Pembersihan**:

  * Logout: proxy hapus mapping; Nomulus invalidasi token.
  * Disconnect/idle: proxy drop mapping; Nomulus biarkan token kadaluarsa via TTL.
* **Header tambahan (opsional)** di proxy: mis. `Proxy-Authorization`/IAP/OIDC bila perlu SSO di depan Nomulus.
* **Error khas**: token hilang/invalid → Nomulus balas unauthorized; proxy sebaiknya relay ke client sebagai error EPP yang sesuai.

Kalau mau, aku bisa sertakan contoh request/response (EPP XML + HTTP headers) yang siap kamu copy-paste untuk uji end-to-end.
