# EPP Connection Checking

This guide covers how to verify and troubleshoot your EPP server connection before using the Go client library.

EPP servers communicate over **TCP port 700** with mutual TLS authentication (RFC 5734 Section 2).

---

## 1. Check Port Reachability

Before testing TLS, confirm the port is open and reachable.

### Using `nc` (netcat)

```bash
nc -zv localhost 700
```

Expected output (port open):
```
Connection to localhost port 700 [tcp/*] succeeded!
```

### Using `telnet`

```bash
telnet localhost 700
```

If the port is open, the server will immediately send an EPP `<greeting>` XML message. Press `Ctrl+]` then `quit` to exit.

---

## 2. Verify TLS Handshake

### Basic TLS check (server certificate only)

```bash
openssl s_client -connect localhost:700 -servername localhost -showcerts -verify_return_error
```

This shows:
- The full server certificate chain
- TLS version negotiated
- Cipher suite selected
- `Verify return code: 0 (ok)` on success

### With client certificate (mutual TLS / mTLS)

EPP requires client certificate authentication. Use:

```bash
openssl s_client -connect localhost:700 \
  -servername localhost \
  -showcerts \
  -verify_return_error \
  -cert ssl-certs/localhost.crt \
  -key ssl-certs/localhost.key
```

Or the short form:

```bash
openssl s_client -connect localhost:700 \
  -cert ssl-certs/localhost.crt \
  -key ssl-certs/localhost.key
```

### Against a remote PANDI EPP server

```bash
openssl s_client -connect epp-sandbox.pandi.id:700 \
  -servername epp-sandbox.pandi.id \
  -showcerts \
  -cert ssl-certs/client.crt \
  -key ssl-certs/client.key
```

---

## 3. Inspect Server Certificate

```bash
openssl s_client -connect localhost:700 -showcerts </dev/null 2>/dev/null \
  | openssl x509 -noout -text
```

Key fields to check:
- **Subject**: Should match the server hostname
- **Subject Alternative Name (SAN)**: Must include `localhost` or `epp-sandbox.pandi.id`
- **Not Before / Not After**: Certificate validity window
- **Issuer**: CA that signed the certificate

### Check certificate expiry

```bash
openssl s_client -connect localhost:700 </dev/null 2>/dev/null \
  | openssl x509 -noout -dates
```

---

## 4. Verify Your Client Certificate

Before connecting, validate that your cert/key pair is correctly matched:

```bash
# Check the certificate details
openssl x509 -in ssl-certs/localhost.crt -noout -text

# Verify key matches certificate (modulus must be identical)
openssl x509 -noout -modulus -in ssl-certs/localhost.crt | md5
openssl rsa  -noout -modulus -in ssl-certs/localhost.key | md5
```

Both `md5` values must match. A mismatch means the key and certificate are from different pairs.

---

## 5. Check TLS Version

This library enforces **TLS 1.2 minimum** by default (see `epp/conn.go`); TLS 1.3 is negotiated when both sides support it. Verify what the server offers:

```bash
# Test TLS 1.3 explicitly
openssl s_client -connect localhost:700 -tls1_3 \
  -cert ssl-certs/localhost.crt \
  -key ssl-certs/localhost.key

# Test TLS 1.2 (the minimum this client accepts)
openssl s_client -connect localhost:700 -tls1_2 \
  -cert ssl-certs/localhost.crt \
  -key ssl-certs/localhost.key
```

A successful `TLSv1.3` line in the output confirms compatibility.

---

## 6. Read the EPP Greeting

After a successful TLS handshake, the EPP server immediately sends a `<greeting>` message (RFC 5730 Section 2.4). You can read it directly with openssl:

```bash
openssl s_client -connect localhost:700 \
  -cert ssl-certs/localhost.crt \
  -key ssl-certs/localhost.key \
  -quiet 2>/dev/null
```

The server will push the greeting XML without you sending anything. Expected output begins with:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
  <greeting>
    <svID>PANDI EPP Server</svID>
    ...
  </greeting>
</epp>
```

---

## 7. Interpreting openssl Output

| Output line | Meaning |
|---|---|
| `Verify return code: 0 (ok)` | Server cert validated successfully |
| `Verify return code: 18 (self signed certificate)` | Server uses self-signed cert — use `EPP_INSECURE_SKIP_VERIFY=true` |
| `Verify return code: 21 (unable to verify the first certificate)` | Intermediate CA missing from chain |
| `no peer certificate available` | TLS handshake failed before cert exchange |
| `CONNECTED(...)` | TCP connection succeeded |
| `SSL handshake has read 0 bytes` | Server closed connection (port blocked or wrong port) |
| `TLSv1.3` in output | TLS version negotiated |

---

## 8. Common Errors & Fixes

### `connection refused`
- EPP server is not running or port 700 is blocked
- Check firewall rules: `sudo ufw status` or `iptables -L`

### `tls: failed to verify certificate: x509: certificate signed by unknown authority`
- Server uses a private CA not in your system trust store
- Set `EPP_INSECURE_SKIP_VERIFY=true` in `.env` for testing
- Or add the CA cert to your system store: `sudo cp ca.crt /usr/local/share/ca-certificates/ && sudo update-ca-certificates`

### `tls: certificate required` / `no client certificate provided`
- The server requires mutual TLS; you must supply `-cert` and `-key`
- Verify cert paths are correct

### `tls: bad certificate`
- Client cert is not trusted by the server's CA
- Contact the registry to ensure your client cert is registered

### `read:errno=0` immediately after connect
- Server closed connection right after TLS handshake
- Possible cause: authentication rejected, IP not whitelisted, or session limit exceeded

### `SSL alert number 40` (handshake_failure)
- TLS version mismatch — try `-tls1_2` vs `-tls1_3` to diagnose
- Cipher suite incompatibility

---

## 9. Quick Health Check Script

Save as `check-epp.sh` and run it to do a full connectivity check:

```bash
#!/usr/bin/env bash
HOST="${EPP_HOST:-localhost}"
PORT="${EPP_PORT:-700}"
CERT="${EPP_CERT_PATH:-ssl-certs/localhost.crt}"
KEY="${EPP_KEY_PATH:-ssl-certs/localhost.key}"

echo "=== EPP Connection Check ==="
echo "Host: $HOST:$PORT"
echo ""

echo "--- 1. Port reachability ---"
nc -zv "$HOST" "$PORT" 2>&1
echo ""

echo "--- 2. TLS handshake ---"
openssl s_client -connect "$HOST:$PORT" \
  -servername "$HOST" \
  -cert "$CERT" \
  -key "$KEY" \
  -verify_return_error \
  -quiet 2>&1 | head -20
echo ""

echo "--- 3. Certificate expiry ---"
openssl s_client -connect "$HOST:$PORT" </dev/null 2>/dev/null \
  | openssl x509 -noout -dates 2>/dev/null
```

---

## References

- **RFC 5734** — EPP Transport over TCP: https://www.rfc-editor.org/rfc/rfc5734.html
- **RFC 5730** — EPP Core (Greeting, Session): https://www.rfc-editor.org/rfc/rfc5730.html
- PANDI EPP Sandbox: `epp-sandbox.pandi.id:700`
- Certificate setup guide: [certificate-setup.md](certificate-setup.md)
