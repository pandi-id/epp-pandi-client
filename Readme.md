# EPP Client

An EPP (Extensible Provisioning Protocol) client library for Go, specifically designed for PANDI (Pengelola Nama Domain Internet Indonesia).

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

Place your certificate files in the `test/` directory:
```
test/
├── cert.pem    # Your client certificate
└── key.pem     # Your private key
```

### 4. Configure Connection

Update `examples/config.go` with your EPP server details:

```go
const HOST string = "epp-sandbox.pandi.id"  // EPP server hostname
const PORT string = "700"                   // EPP server port
const USERNAME string = "your-username"     // Your EPP username
const PASSWORD string = "your-password"     // Your EPP password
const CERTPATH string = "test/cert.pem"     // Path to certificate file
const KEYPATH string = "test/key.pem"       // Path to private key file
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
4. **TLS Version**: Minimum TLS 1.2 is enforced for security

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
      <domain:info xmlns:domain="urn:ietf:params:xml:ns:domain-1.0" xmlns="urn:ietf:params:xml:ns:domain-1.0">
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

**Solution**: Enable `InsecureSkipVerify` mode in `examples/config.go`:

```go
// Set to true to skip server certificate verification (for development/testing with self-signed certs)
const INSECURE_SKIP_VERIFY bool = true
```

### Configuration Options

1. **For Development/Testing** (most EPP environments):
   ```go
   const INSECURE_SKIP_VERIFY bool = true  // Skip certificate verification
   ```

2. **For Production** (if you have the server's CA certificate):
   ```go
   const INSECURE_SKIP_VERIFY bool = false  // Verify certificates
   ```
   And add the CA certificate to your system trust store or load it in code.

### Testing Your Connection

Run the built-in connection test:
```bash
go run main.go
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

