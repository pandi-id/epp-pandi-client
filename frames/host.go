package frames

// HostCheckType represents an EPP <check> command for host objects.
// RFC 5732 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.1
type HostCheckType struct {
	Check HostCheck `xml:"urn:ietf:params:xml:ns:host-1.0 command>check>check"`
}

// HostCheck holds the list of fully-qualified host names to be checked.
type HostCheck struct {
	Names []string `xml:"name"`
}

// SetMultiHost sets the host names to be checked.
func (h *HostCheckType) SetMultiHost(hosts []string) {
	h.Check.Names = hosts
}

// HostInfoType represents an EPP <info> command for host objects.
// RFC 5732 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.1.2
type HostInfoType struct {
	Info HostInfo `xml:"urn:ietf:params:xml:ns:host-1.0 command>info>info"`
}

// HostInfo holds the host name to be queried.
type HostInfo struct {
	Name string `xml:"name"`
}

// SetHost sets the host name to be queried.
func (h *HostInfoType) SetHost(host string) {
	h.Info.Name = host
}

// HostDeleteType represents an EPP <delete> command for host objects.
// RFC 5732 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.2.2
//
// The server returns result code 2305 if the host is linked to any domain.
type HostDeleteType struct {
	Delete HostDelete `xml:"urn:ietf:params:xml:ns:host-1.0 command>delete>delete"`
}

// HostDelete holds the host name to be deleted.
type HostDelete struct {
	Name string `xml:"name"`
}

// SetHost sets the host name to be deleted.
func (h *HostDeleteType) SetHost(host string) {
	h.Delete.Name = host
}
