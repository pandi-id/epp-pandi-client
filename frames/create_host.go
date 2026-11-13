package frames

import "fmt"

// Reference: https://datatracker.ietf.org/doc/html/rfc5732#section-3.2.1
// HostCreateType represents a host create command.
type HostCreateType struct {
	Create HostCreate `xml:"urn:ietf:params:xml:ns:host-1.0 command>create>create"`
}

// HostCreate represents a host create request to the EPP server.
type HostCreate struct {
	Name    string        `xml:"name"`
	Address []HostAddress `xml:"addr,omitempty"`
}

// HostAddress represents an IP address belonging to a host.
type HostAddress struct {
	Address string `xml:",chardata"`
	IP      IPType `xml:"ip,attr"`
}

// IPType represents IP type, that is the IP version
type IPType string

// Constants representing allowed values for IP type.
const (
	HostIPv4 IPType = "v4"
	HostIPv6 IPType = "v6"
)

func (h *HostCreateType) SetHost(host string) {
	h.Create.Name = host
}

// Validate requires the host name and well-formed glue entries.
// RFC 5732 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.1
func (h *HostCreateType) Validate() error {
	if h.Create.Name == "" {
		return fmt.Errorf("host create: name is required")
	}
	for _, a := range h.Create.Address {
		if a.Address == "" || (a.IP != HostIPv4 && a.IP != HostIPv6 && a.IP != "") {
			return fmt.Errorf("host create: addr requires a value and ip of v4 or v6")
		}
	}
	return nil
}

func (h *HostCreateType) AddAddr(host HostAddress) {
	h.Create.Address = append(h.Create.Address, host)
}
