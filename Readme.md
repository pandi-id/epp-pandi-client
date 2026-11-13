# EPP Client

An EPP (Extensible Provisioning Protocol) client library for Go. It was built for
PANDI (Pengelola Nama Domain Internet Indonesia) but is registry-neutral: the
services requested at login are negotiated from the server greeting and every
extension is optional, so it works against gTLD and other ccTLD registries too.

Supported: RFC 5730–5734 (core, domain, host, contact, TCP transport),
RFC 5910 (DNSSEC), RFC 3915 (RGP restore), RFC 8334 (launch phases: sunrise,
claims, applications), RFC 7848 (TMCH signed marks, `.smd` file parsing),
RFC 8748 (fees, plus the `fee-0.21` draft), IDN (`idn-1.0` and Verisign
`idnLang-1.0`), and IIS 1.2.

## Certificate Setup

Before using this client, you need to set up client certificates for EPP authentication:

### 1. Obtain Certificates

You'll need:
- **Client Certificate** (`cert.pem`): Your client certificate (may include intermediate certificates)
- **Private Key** (`key.pem`): The private key corresponding to your certificate
- **CA Certificate** (optional): Root or intermediate CA certificates if not in system store

### 2. Certificate File Format

The certificate file should contain:
```
-----BEGIN CERTIFICATE-----
[Your client certificate]
-----END CERTIFICATE-----
-----BEGIN CERTIFICATE-----
[Intermediate certificate if needed]
-----END CERTIFICATE-----
```

**Important**: Do NOT include the root CA certificate in the client certificate file.

### 3. Place Certificate Files

Place your certificate files in the `ssl-certs/` directory (gitignored), or anywhere
referenced by `EPP_CERT_PATH` / `EPP_KEY_PATH`:
```
ssl-certs/
├── localhost.crt    # Your client certificate
└── localhost.key    # Your private key
```

### 4. Configure Connection

Create a `.env` file in the project root directory:

```bash
# Copy the example file
cp .env.example .env

# Edit the .env file with your configuration
```

`.env` file format:

```bash
# EPP Server Configuration
EPP_HOST=epp-sandbox.pandi.id
EPP_PORT=700

# EPP Credentials
EPP_USERNAME=your-username
EPP_PASSWORD=your-password

# TLS Certificate Paths
EPP_CERT_PATH=ssl-certs/localhost.crt
EPP_KEY_PATH=ssl-certs/localhost.key

# Security Settings (set to true only for development/testing)
EPP_INSECURE_SKIP_VERIFY=false
```

**Note**: The `.env` file is automatically loaded by the examples. Never commit your `.env` file to version control.

## Running Examples

### Quick Start

```bash
# 1. Copy the example environment file
cp .env.example .env

# 2. Edit .env with your credentials and certificate paths
nano .env

# 3. Run one command inside a full session (login → command → logout)
go run ./examples/cmd/eppctl check-domain example.id
EPP_DEBUG=true go run ./examples/cmd/eppctl hello     # prints every XML frame

# 4. Or use the menu runner and uncomment examples in it
go run ./examples/cmd/epp-client/main.go
```

See `eppctl --help` output for the full command list (`check-domain`, `info-domain`,
`check-contact`, `info-contact`, `check-host`, `info-host`, `poll`, `poll-ack`,
`multi-session`).

### Running Specific Examples

The menu runner (`examples/cmd/epp-client/main.go`) contains commented-out examples. Uncomment the ones you want to run:

```go
func main() {
    // Test connection (enabled by default)
    examples.TestConnection()

    // Uncomment to run specific examples:
    // examples.ExampleSecureLogin()
    // examples.CheckDomain()
    // examples.CreateDomain()
    // etc.
}
```

## Usage Examples

### Secure Connection (Recommended)

```go
package main

import (
    "log"
    "github.com/al0fayz/epp-pandi-client/examples"
)

func main() {
    // Validate certificates first
    if err := examples.ValidateCertificates(); err != nil {
        log.Fatalf("Certificate validation failed: %v", err)
    }
    
    // Create secure connection
    client, err := examples.Login()
    if err != nil {
        log.Fatalf("Login failed: %v", err)
    }
    defer client.Close()
    
    // Use client for EPP operations...
}
```

### Testing with Self-Signed Certificates

```go
// WARNING: Only use for testing with self-signed certificates
client, err := examples.LoginInsecure()
if err != nil {
    log.Fatalf("Insecure login failed: %v", err)
}
defer client.Close()
```

## Security Notes

1. **Production**: Always use `Login()` for production environments with proper certificate validation
2. **Testing**: Use `LoginInsecure()` only for testing with self-signed certificates
3. **Certificate Validation**: The client validates server certificates against system root CAs
4. **TLS Version**: TLS 1.2 is the minimum (RFC 5734 §9 / ICANN). Set `tls.Config.MinVersion` to `tls.VersionTLS13` via `WithTLSConfig` to require 1.3.

## Troubleshooting

### Certificate Issues

1. **Certificate not found**: Ensure files exist in the correct paths
2. **Certificate load error**: Check that cert.pem and key.pem match and are in correct format
3. **Connection fails**: Verify the server hostname matches the certificate's Subject Alternative Name (SAN)

### Testing Certificate Setup

```go
examples.ValidateCertificates()  // Check if certificates can be loaded
examples.ExampleSecureLogin()    // Test secure connection
```

To generate XML to be used for a client, use the specified type for this.

```go
domainInfo := types.DomainInfoType{
    Info: types.DomainInfo{
        Name: types.DomainInfoName{
            Name:  "example.se",
            Hosts: types.DomainHostsAll,
        },
    },
}

bytes, err := Encode(
    domainInfo,
    ClientXMLAttributes(),
)

if err != nil {
    panic(err)
}
```

The above code will generate the following XML.

```xml
<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
  <command>
    <info>
      <domain:info xmlns:domain="urn:ietf:params:xml:ns:domain-1.0">
        <domain:name hosts="all">example.se</domain:name>
      </domain:info>
    </info>
  </command>
</epp>
```

To unmarshal already created XML no matter the namespace or alias, use the auto
genrated types. The XML listed above could be unmarshaled like this.

```go
request := DomainInfoTypeIn{}

if err := xml.Unmarshal(inData, &request); err != nil {
    panic(err)
}

fmt.Println(request.Info.Name.Name) // Prints `example.se`
```

## Handling EPP Server Certificate Issues

EPP servers commonly use self-signed certificates or certificates issued by private/internal Certificate Authorities that aren't in the public trust store. This is normal for EPP infrastructure.

### Quick Fix for Certificate Verification Errors

If you get errors like:
```
tls: failed to verify certificate: x509: "server" certificate is not trusted
```

**Solution**: Enable `InsecureSkipVerify` mode in your `.env` file:

```bash
EPP_INSECURE_SKIP_VERIFY=true
```

### Configuration Options

1. **For Development/Testing** (most EPP environments):
   ```bash
   EPP_INSECURE_SKIP_VERIFY=true
   ```

2. **For Production** (if you have the server's CA certificate):
   ```bash
   EPP_INSECURE_SKIP_VERIFY=false
   ```
   And add the CA certificate to your system trust store or load it in code.

### Testing Your Connection

Run the built-in connection test:
```bash
go run ./examples/cmd/epp-client/main.go
```

This will:
- ✅ Validate your client certificates
- 🔗 Test connection to your EPP server  
- 📋 Show whether certificate verification is enabled/disabled
- 💡 Provide suggestions if connection fails

### Why This is Safe for EPP

EPP (Extensible Provisioning Protocol) is typically used in controlled environments where:
- Servers use internal/private certificates
- Communication happens over private networks or VPNs
- Registry operators manage their own PKI infrastructure
- Client authentication relies on client certificates (mutual TLS)

The `InsecureSkipVerify` option skips **server** certificate verification but still maintains:
- ✅ TLS encryption
- ✅ Client certificate authentication  
- ✅ Data integrity and confidentiality

## References

### XSD files

All XSD schemas can be found att [IANA web
page](https://www.iana.org/assignments/xml-registry/xml-registry.xhtml). XSD
files from this repository linked below.

* [contact-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/contact-1.0.xsd)
* [domain-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/domain-1.0.xsd)
* [epp-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/epp-1.0.xsd)
* [eppcom-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/eppcom-1.0.xsd)
* [host-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/host-1.0.xsd)
* [secDNS-1.0.xsd](https://www.iana.org/assignments/xml-registry/schema/secDNS-1.0.xsd)
* [secDNS-1.1.xsd](https://www.iana.org/assignments/xml-registry/schema/secDNS-1.1.xsd)

### EPP RFC

* [RFC 5730 Extensible Provisioning Protocol (EPP)](http://www.rfc-editor.org/rfc/rfc5730.txt)
* [RFC 5731 Extensible Provisioning Protocol (EPP) Domain Name Mapping](http://www.rfc-editor.org/rfc/rfc5731.txt)
* [RFC 5732 Extensible Provisioning Protocol (EPP) Host Mapping](http://www.rfc-editor.org/rfc/rfc5732.txt)
* [RFC 5733 Extensible Provisioning Protocol (EPP) Contact Mapping](http://www.rfc-editor.org/rfc/rfc5733.txt)
* [RFC 5734 Extensible Provisioning Protocol (EPP) Transport over TCP](http://www.rfc-editor.org/rfc/rfc5734.txt)
* [RFC 5910 Domain Name System (DNS) Security Extensions Mapping for the Extensible Provisioning Protocol (EPP)](http://www.rfc-editor.org/rfc/rfc5910.txt)

## Load Testing

This library includes comprehensive load testing tools to benchmark EPP server capacity under various workloads.

### Available Benchmarks

**1. Basic Load Testing** (`examples/benchmark_load.go`)
- Test EPP server with concurrent clients
- Configurable: client count, requests per client, rate limiting
- Measures: success rate, latency (min/max/avg), throughput
- Operations: check, info, hello

**2. Session Pool Testing** (`examples/benchmark_pool.go`)
- Test session pooling efficiency under load
- Demonstrates connection reuse benefits
- Configurable: pool size (min/max), workers, rate limiting
- Tracks pool statistics: active, idle, exhausted sessions

**3. Rate Limiting Comparison** (`examples/benchmark_ratelimit.go`)
- Compare different rate limit configurations
- Identical workload across different rate limits
- Shows impact of rate limiting on throughput and latency
- Helps determine optimal rate limit for your EPP server

### Running Load Tests

#### Quick Start - Presets

```go
package main

import "github.com/al0fayz/epp-pandi-client/examples"

func main() {
    // Basic load test presets
    examples.BenchmarkCheckDomainLight()   // 5 clients × 10 req
    examples.BenchmarkCheckDomainMedium()  // 10 clients × 20 req
    examples.BenchmarkCheckDomainHeavy()   // 20 clients × 50 req
    
    // Session pool tests
    examples.BenchmarkPoolCheckDomainLight()   // Pool: 2-5 sessions
    examples.BenchmarkPoolCheckDomainMedium()  // Pool: 3-10 sessions
    examples.BenchmarkPoolCheckDomainHeavy()   // Pool: 5-20 sessions
    
    // Rate limiting comparison
    examples.CompareRateLimits()  // Test 10, 50, 100, 200 req/sec
}
```

#### Custom Configuration

```go
// Custom basic load test
config := examples.BenchmarkConfig{
    ConcurrentClients: 15,
    RequestsPerClient: 30,
    RateLimit:         75.0,  // requests per second
    Operation:         "check",
    Domain:            "example.id",
    Timeout:           30 * time.Second,
}
result, err := examples.RunLoadTest(config)

// Custom pool test
poolConfig := examples.PoolBenchmarkConfig{
    MinSessions:       3,
    MaxSessions:       12,
    MaxIdleTime:       5 * time.Minute,
    ConcurrentWorkers: 25,
    RequestsPerWorker: 40,
    RateLimit:         80.0,
    Operation:         "check",
    Domain:            "example.id",
    Timeout:           30 * time.Second,
}
poolResult, err := examples.RunPoolLoadTest(poolConfig)
```

### Benchmark Operations

**Supported Operations:**
- `check` - Domain availability check (lightweight, recommended for load testing)
- `info` - Domain information query (moderate load)
- `hello` - Server greeting (minimal load, connection testing)

### Understanding Results

```
=== Load Test Results ===
Total Requests:      200
Successful:          198 (99.00%)
Failed:              2 (1.00%)

Performance Metrics:
Total Duration:      12.5s
Requests/sec:        16.0
Min Latency:         45ms
Max Latency:         780ms
Avg Latency:         125ms
```

**Key Metrics:**
- **Success Rate**: Should be >95% for healthy server
- **Throughput (req/sec)**: Effective rate (may be lower than configured rate limit)
- **Latency**: Average should be <200ms for check operations
- **Pool Stats**: High idle count = good connection reuse

### Performance Recommendations

**Rate Limiting Guidelines:**
- **Development/Testing**: 10-20 req/sec
- **Light Production Load**: 50 req/sec
- **Medium Production Load**: 100 req/sec with session pooling
- **Heavy Production Load**: 200+ req/sec with large session pool (10-20 connections)

**Session Pool Guidelines:**
- **Min Sessions**: 2-5 (always-warm connections)
- **Max Sessions**: 2-4× concurrent workers
- **Max Idle Time**: 5-10 minutes (balance between reuse and server resources)

**Important Notes:**
- Always test during off-peak hours first
- Start with light load and gradually increase
- Monitor EPP server resources (CPU, memory, connections)
- Coordinate with registry operator for large-scale testing
- Some EPP servers enforce server-side rate limits
- Connection failures may indicate rate limiting or server overload

### Example Output

```bash
$ go run ./examples/cmd/epp-client/main.go

=== EPP Load Test Configuration ===
Concurrent Clients: 10
Requests per Client: 20
Rate Limit: 50.00 req/sec
Operation: check
Timeout: 30s

Connecting clients...
Client 0: Connected and logged in
Client 1: Connected and logged in
...
Running load test...

=== Load Test Results ===
Total Requests:      200
Successful:          200 (100.00%)
Failed:              0 (0.00%)

Performance Metrics:
Total Duration:      4.2s
Requests/sec:        47.62
Min Latency:         38ms
Max Latency:         245ms
Avg Latency:         89ms

=== End of Results ===
```

## Project Structure

```
epp-pandi-client/
├── cmd/
│   └── epp-client/        # Example application entry point
│       └── main.go        # Main executable
├── epp/                   # Core EPP client library
│   ├── conn.go           # Connection management
│   ├── domain.go         # Domain operations
│   ├── contact.go        # Contact operations
│   ├── host.go           # Host operations
│   ├── poll.go           # Poll operations
│   ├── options.go        # Functional options pattern
│   ├── interfaces.go     # Interface definitions
│   ├── pool.go           # Session pooling
│   ├── builder.go        # Builder pattern for domain creation
│   ├── transaction.go    # Transaction ID generator
│   ├── ratelimit.go      # Rate limiting
│   ├── certloader.go     # Dynamic certificate loading
│   └── *_test.go         # Unit tests and benchmarks
├── frames/               # EPP XML frame structures
│   ├── domain.go         # Domain frame types
│   ├── contact.go        # Contact frame types
│   ├── host.go           # Host frame types
│   └── response*.go      # Response frame types
├── examples/             # Usage examples
│   ├── config.go         # Configuration loader (.env)
│   ├── login.go          # Login examples
│   ├── benchmark_load.go      # Basic load testing
│   ├── benchmark_pool.go      # Session pool load testing
│   ├── benchmark_ratelimit.go # Rate limiting comparison
│   ├── *_domain.go       # Domain operation examples
│   ├── *_contact.go      # Contact operation examples
│   └── *_host.go         # Host operation examples
├── testdata/             # Test fixtures
│   └── golden/           # Golden XML test files
├── .env.example          # Environment configuration template
├── .gitignore            # Git ignore rules
├── go.mod                # Go module definition
└── README.md             # This file
```

### Module Organization

- **epp/**: Core library - import this in your projects
- **frames/**: XML data structures - used by epp package
- **examples/**: Reference implementations - copy and adapt
- **cmd/**: Executable programs - for testing and demonstrations


