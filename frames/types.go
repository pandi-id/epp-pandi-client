// Package frames defines the Go types corresponding to EPP XML elements
// across the core RFCs (5730/5731/5732/5733/5734) and standard extensions
// (RFC 3915 RGP, RFC 5910 DNSSEC, RFC 8334 Launch, the IETF Fee draft).
//
// The types map directly to XML via struct tags. They handle marshal /
// unmarshal only and do not enforce protocol-level validity — that
// responsibility lies with the EPP server (or the caller before sending).
package frames

import "fmt"

// XML namespaces defined by the core EPP RFCs.
const (
	NameSpaceContact = "urn:ietf:params:xml:ns:contact-1.0"
	NameSpaceDomain  = "urn:ietf:params:xml:ns:domain-1.0"
	NameSpaceEPP10   = "urn:ietf:params:xml:ns:epp-1.0"
	NameSpaceHost    = "urn:ietf:params:xml:ns:host-1.0"
)

// AliasToNameSpace returns the full namespace URI for a known alias, or "" if unknown.
func AliasToNameSpace(alias string) string {
	ns, _ := AliasToNameSpaceErr(alias)
	return ns
}

// AliasToNameSpaceErr returns the full namespace URI for a known alias.
// Returns an error for unrecognised aliases to prevent silent XML namespace omissions.
func AliasToNameSpaceErr(alias string) (string, error) {
	switch alias {
	case "contact":
		return NameSpaceContact, nil
	case "domain":
		return NameSpaceDomain, nil
	case "host":
		return NameSpaceHost, nil
	}
	return "", fmt.Errorf("frames: unknown namespace alias %q", alias)
}

// Empty returns a non-nil value to use as an empty tag where the tag is defined
// with `omitempty` and would otherwise not be visible.
func Empty() *EmptyTag {
	return &EmptyTag{}
}

// EmptyTag represents a tag that can not have any value. This is used for
// instances to know where a tag was set or not by assigning the parent tag to a
// pointer to this type.
type EmptyTag struct{}

// CheckType represents the data from any kind of check command.
type CheckType struct {
	Name   CheckName `xml:"name"`
	Reason string    `xml:"reason,omitempty"`
}

// CheckName represents the name in a check command.
type CheckName struct {
	Value     string `xml:",chardata"`
	Available bool   `xml:"avail,attr"`
}

// PendingActivationNotificationName represents the name in pending activation
// notification data sets.
type PendingActivationNotificationName struct {
	Name                    string `xml:",chardata"`
	PendingActivationResult bool   `xml:"paResult,attr,omitempty"`
}
