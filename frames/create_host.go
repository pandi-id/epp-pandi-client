package frames

// HostCreateType represents an EPP <create> command for host objects.
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
//
// IP addresses are required for in-bailiwick hosts (hosts whose name falls
// under a zone the registry operates) and MUST be omitted for out-of-bailiwick
// hosts.
type HostCreateType struct {
	Create HostCreate `xml:"urn:ietf:params:xml:ns:host-1.0 command>create>create"`
}

// HostCreate holds the body of a host create command.
type HostCreate struct {
	Name    string        `xml:"name"`
	Address []HostAddress `xml:"addr,omitempty"`
}

// HostAddress represents a glue IP address belonging to a host.
// RFC 5732 Section 2.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-2.2
type HostAddress struct {
	Address string `xml:",chardata"`
	IP      IPType `xml:"ip,attr"`
}

// IPType identifies the IP version of a glue address ("v4" or "v6").
type IPType string

const (
	HostIPv4 IPType = "v4"
	HostIPv6 IPType = "v6"
)

// SetHost sets the host name to be created.
func (h *HostCreateType) SetHost(host string) {
	h.Create.Name = host
}

// AddAddr appends a glue IP address to the host create command.
func (h *HostCreateType) AddAddr(addr HostAddress) {
	h.Create.Address = append(h.Create.Address, addr)
}
