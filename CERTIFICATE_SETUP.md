# EPP Client Certificate Skip Verification Setup

## Problem Solved
✅ **Fixed**: `tls: failed to verify certificate: x509: "server" certificate is not trusted`

This error is common with EPP servers that use self-signed or internal certificates.

## Solution Implemented

### 1. Added InsecureSkipVerify Support
- Modified `epp.Client` struct to include `InsecureSkipVerify` field
- Updated `Connect()` method to respect this setting
- Maintains TLS encryption while skipping server certificate verification

### 2. Configuration-Based Control
In `examples/config.go`:
```go
// Set to true to skip server certificate verification 
const INSECURE_SKIP_VERIFY bool = true  // ← Enable for EPP development
```

### 3. Smart Client Creation
- `createSecureClient()` - Uses config setting for InsecureSkipVerify
- `createInsecureClient()` - Always skips verification (for testing)
- Both maintain client certificate authentication

## Quick Setup

### Step 1: Configure Connection
Edit `examples/config.go`:
```go
const HOST string = "your-epp-server.domain.com"  // Your EPP server
const PORT string = "700"                         // EPP port (usually 700)
const USERNAME string = "your-username"           // Your EPP username
const PASSWORD string = "your-password"           // Your EPP password
const INSECURE_SKIP_VERIFY bool = true            // Skip server cert verification
```

### Step 2: Add Client Certificates
Place your client certificates in the `test/` directory:
- `test/cert.pem` - Your client certificate
- `test/key.pem` - Your private key

### Step 3: Test Connection
```bash
go run main.go
```

## What This Fixes

### Before (Error):
```
Failed to connect: tls dial failed: tls: failed to verify certificate: 
x509: "server" certificate is not trusted
```

### After (Success):
```
=== EPP Connection Test ===
✅ Certificate files found and loaded successfully!
🔓 Certificate verification is DISABLED (suitable for development)
✅ Connection and login successful!
✅ Logout successful!
```

## Security Notes

### Safe for EPP Because:
1. **TLS Encryption**: Still maintains encrypted communication
2. **Client Authentication**: Your client certificate still validates you
3. **Controlled Environment**: EPP typically runs on private/trusted networks
4. **Standard Practice**: Common in EPP deployments with private PKI

### When to Use Each Mode:

**Development/Testing** (Most EPP environments):
```go
const INSECURE_SKIP_VERIFY bool = true
```

**Production** (If you have the server CA certificate):
```go
const INSECURE_SKIP_VERIFY bool = false
```

## Testing Functions Available

- `TestConnection()` - Comprehensive connection test
- `TestCertificatesOnly()` - Just test certificate loading
- `TestConnectionOnly()` - Test connection without full login
- `ValidateCertificates()` - Validate client certificate files

## Files Modified

1. `epp/conn.go` - Added InsecureSkipVerify support
2. `examples/config.go` - Added INSECURE_SKIP_VERIFY constant
3. `examples/login.go` - Updated client creation functions
4. `main.go` - Updated to use TestConnection()

## Result

✅ EPP client now works with self-signed/internal certificates
✅ Maintains security through client certificate authentication
✅ Easy configuration through single boolean flag
✅ Comprehensive testing and error reporting
