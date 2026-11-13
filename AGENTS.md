# AGENTS.md - EPP PANDI Client Development Guidelines

## Project Context

This is an EPP (Extensible Provisioning Protocol) client library for Go, specifically designed for PANDI (Pengelola Nama Domain Internet Indonesia). The library implements RFC 5730-5734 specifications for domain registry operations.

## RFC References

### Core EPP Specifications

- **RFC 5730**: Extensible Provisioning Protocol (EPP) - Core protocol
- **RFC 5731**: EPP Domain Name Mapping - Domain operations
- **RFC 5732**: EPP Host Mapping - Nameserver operations  
- **RFC 5733**: EPP Contact Mapping - Contact operations
- **RFC 5734**: EPP Transport over TCP - Network transport
- **RFC 5910**: DNS Security Extensions Mapping for EPP - DNSSEC operations

### Quick Reference Links

- IANA EPP Registry: https://www.iana.org/assignments/xml-registry/xml-registry.xhtml
- RFC Index: https://www.rfc-editor.org/rfc/

## Code Documentation Standards

### 1. RFC-Based Comments (MANDATORY for Protocol Code)

When implementing or modifying EPP protocol code in `epp/` or `frames/`, **ALWAYS include RFC references in comments**.

#### Format

```go
// MethodName implements [operation] according to RFC XXXX Section Y.Z
// RFC Reference: https://www.rfc-editor.org/rfc/rfcXXXX.html#section-Y.Z
//
// Brief description of what this does and why.
// Note any deviations or extensions from the RFC.
func MethodName() {}
```

#### Examples

**Good - Domain Operations:**

```go
// CheckDomain implements the EPP <check> command for domain objects.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
//
// This command checks the availability of one or more domain names.
// Returns availability status for each domain queried.
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error) {
    // Implementation
}
```

**Good - Connection Management:**

```go
// Connect establishes a TLS connection to the EPP server and reads the greeting.
// RFC 5734 Section 2: https://www.rfc-editor.org/rfc/rfc5734.html#section-2
//
// The server MUST send a greeting after connection is established.
// TLS 1.3 minimum version enforced per modern security standards.
func (c *Client) Connect(addr string) ([]byte, error) {
    // Implementation
}
```

**Good - Frame Structures:**

```go
// DomainCreateType represents an EPP domain <create> command.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// Required elements: name, registrant
// Optional elements: period, ns, contact, authInfo
type DomainCreateType struct {
    Create DomainCreate `xml:"urn:ietf:params:xml:ns:domain-1.0 command>create>create"`
}
```

**Bad - Missing RFC Reference:**

```go
// CheckDomain checks domain availability
func (c *Client) CheckDomain(ctx context.Context, domain *frames.DomainCheckType) ([]byte, error) {
    // Missing: RFC reference, section number, protocol context
}
```

### 2. When RFC Comments Are Required

**ALWAYS include RFC references for:**

- ✅ EPP command implementations (Check, Info, Create, Update, Delete, Transfer, Renew)
- ✅ EPP frame structures in `frames/` package
- ✅ Protocol-specific logic (XML encoding, transaction IDs, response parsing)
- ✅ Connection and transport layer code
- ✅ Authentication and security implementations

**RFC comments NOT required for:**

- ❌ Internal utility functions (helpers, formatters)
- ❌ Builder patterns and convenience APIs
- ❌ Configuration and options management
- ❌ Test code and benchmarks
- ❌ Example code in `examples/` package

### 3. Comment Levels by Package

#### `epp/` Package (Core Protocol)

**Required:** RFC references on all public functions implementing EPP commands

```go
// Login authenticates the client with the EPP server.
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
//
// Establishes an authenticated session. Must be called after Connect() and before
// other commands. Session remains valid until Logout() or connection closes.
func (c *Client) Login(ctx context.Context, username, password string) ([]byte, error)
```

#### `frames/` Package (XML Structures)

**Required:** RFC references on all type definitions representing EPP elements

```go
// DomainInfoType represents an EPP domain <info> command.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
//
// Queries detailed information about a domain object including status, 
// contacts, nameservers, and registration dates.
type DomainInfoType struct {
    Info DomainInfo `xml:"urn:ietf:params:xml:ns:domain-1.0 command>info>info"`
}
```

#### `examples/` Package

**Optional:** Brief functional descriptions, RFC references only if demonstrating specific protocol feature

```go
// CreateDomain demonstrates domain creation with full configuration.
// See RFC 5731 Section 3.2.1 for protocol details.
func CreateDomain() {
    // Example implementation
}
```

### 4. Deviations and Extensions

If implementing non-standard behavior or PANDI-specific extensions:

```go
// CreateDomain creates a new domain registration.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// PANDI Policy: a "billing" contact is REQUIRED for .id domains.
// (The "billing" contact type itself is standard RFC 5731 contactAttrType;
// only the requirement to supply one is PANDI policy.)
func (c *Client) CreateDomain(ctx context.Context, domain *frames.DomainCreateType) ([]byte, error)
```

### 5. XML Namespace Documentation

When defining XML structures, document the namespace mapping:

```go
// NameSpaceDomain is the XML namespace for EPP domain objects.
// Defined in RFC 5731: urn:ietf:params:xml:ns:domain-1.0
const NameSpaceDomain = "urn:ietf:params:xml:ns:domain-1.0"

// NameSpaceContact is the XML namespace for EPP contact objects.
// Defined in RFC 5733: urn:ietf:params:xml:ns:contact-1.0  
const NameSpaceContact = "urn:ietf:params:xml:ns:contact-1.0"
```

### 6. Response Code Documentation

Document EPP result codes with their meanings:

```go
// EPP Result Codes (RFC 5730 Section 3.0)
const (
    CodeSuccess             = 1000 // Command completed successfully
    CodeSuccessPending      = 1001 // Command completed successfully; action pending
    CodeSuccessNoMessages   = 1300 // Command completed successfully; no messages
    CodeSuccessAckMessage   = 1301 // Command completed successfully; ack to dequeue
    
    CodeUnknownCommand      = 2000 // Unknown command
    CodeSyntaxError         = 2001 // Command syntax error
    CodeAuthFailed          = 2200 // Authentication error
    // ... more codes with RFC references
)
```

## Implementation Checklist

When adding new EPP functionality:

- [ ] Implement core function in `epp/` with RFC reference comment
- [ ] Create/update frame types in `frames/` with RFC reference comment  
- [ ] Add unit tests in `epp/*_test.go`
- [ ] Create usage example in `examples/`
- [ ] Document any PANDI-specific extensions
- [ ] Update README.md if adding major feature

## AI Agent Instructions

When modifying this codebase:

1. **READ RFCs First**: Before implementing EPP commands, consult the relevant RFC section
2. **Copy RFC URL**: Include direct section links in comments (e.g., `#section-3.1.1`)
3. **Document Deviations**: If PANDI requires non-standard behavior, document it clearly
4. **Preserve Existing Comments**: When refactoring, keep RFC references intact
5. **Test Against Spec**: Ensure XML output matches RFC examples
6. **Namespace Accuracy**: Verify XML namespaces match RFC definitions exactly

## Testing Standards

```go
// TestDomainCheck verifies domain availability checking per RFC 5731 Section 3.1.1.
// Tests both available and unavailable domain responses.
func TestDomainCheck(t *testing.T) {
    // Test implementation
}
```

## Error Messages

Include protocol context in error messages:

```go
if response.Result[0].Code != 1000 {
    return fmt.Errorf("EPP command failed (RFC 5730 result code %d): %s", 
        response.Result[0].Code, response.Result[0].Message)
}
```

## Version History

- **2025-03-11**: Initial AGENTS.md created with RFC commenting standards
- **Context**: EPP client for PANDI (Indonesian domain registry)
- **Specifications**: RFC 5730-5734, RFC 5910

## Questions?

If unclear about which RFC section applies:

1. Check the IANA EPP registry: https://www.iana.org/assignments/xml-registry/
2. Search RFC 5730 (core) first, then specific RFCs (5731-5734)
3. Look at existing similar code for reference patterns
4. Document uncertainty: `// TODO: Verify RFC section for [feature]`

---

**Remember**: RFC references are documentation, not clutter. They help:
- Future maintainers understand protocol requirements
- Identify non-compliant implementations quickly
- Trace behavior to authoritative specifications
- Distinguish standard EPP from PANDI extensions
