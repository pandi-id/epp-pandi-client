package frames

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
)

// DomainCreateType implements the EPP <create> command for domain objects.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// The Extension field carries an optional DNSSEC or launch extension inside
// <command><extension>...</extension></command>, as a sibling of <create>.
// Use DNSSECExtensionCreateType or LaunchExtensionCreateType as the value.
type DomainCreateType struct {
	Create    DomainCreate    `xml:"urn:ietf:params:xml:ns:domain-1.0 command>create>create"`
	Extension *ExtensionBlock `xml:"command>extension,omitempty"`
}

// ExtensionBlock wraps any extension payload that sits inside
// <command><extension>...</extension></command>.
// Assign one of the typed extension structs (e.g. DNSSECExtensionCreateType,
// LaunchExtensionCreateSunriseType, etc.) to the Value field.
type ExtensionBlock struct {
	Value interface{} `xml:",any,omitempty"`
}

// MarshalXML writes the wrapped Value directly as the children of the
// <extension> element. Without this, encoding/xml would use the field name
// and emit <extension><Value>...</Value></extension>, which is not valid EPP.
// RFC 5730 Section 2.7.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.7.3
func (e ExtensionBlock) MarshalXML(enc *xml.Encoder, start xml.StartElement) error {
	if e.Value == nil {
		return nil
	}
	if multi, ok := e.Value.(Extensions); ok {
		// Extensions renders itself as the <extension> element.
		return enc.EncodeElement(multi, start)
	}
	if _, ok := e.Value.(xml.Marshaler); ok {
		// The value writes its own root element (e.g. <fee:check>); wrap it.
		if err := enc.EncodeToken(start); err != nil {
			return err
		}
		if err := enc.Encode(e.Value); err != nil {
			return err
		}
		return enc.EncodeToken(start.End())
	}
	// Plain wrapper struct (e.g. DNSSECExtensionCreateType{Create ...}):
	// its fields become the children of <extension>.
	return enc.EncodeElement(e.Value, start)
}

// encodeUnwrapped writes v's XML without the element named after its Go type,
// so a wrapper struct such as RgpUpdateType{Rgp ...} contributes only its
// field elements. Values implementing xml.Marshaler are encoded as-is.
func encodeUnwrapped(enc *xml.Encoder, v interface{}) error {
	if _, ok := v.(xml.Marshaler); ok {
		return enc.Encode(v)
	}
	b, err := xml.Marshal(v)
	if err != nil {
		return err
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	depth := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 {
				continue // skip the Go type wrapper
			}
			// Drop xmlns attributes; the encoder re-declares namespaces itself.
			attrs := t.Attr[:0]
			for _, a := range t.Attr {
				if a.Name.Local != "xmlns" && a.Name.Space != "xmlns" {
					attrs = append(attrs, a)
				}
			}
			t.Attr = attrs
			if err := enc.EncodeToken(t); err != nil {
				return err
			}
		case xml.EndElement:
			depth--
			if depth == 0 {
				continue
			}
			if err := enc.EncodeToken(t); err != nil {
				return err
			}
		case xml.CharData:
			if depth >= 2 {
				if err := enc.EncodeToken(xml.CopyToken(t)); err != nil {
					return err
				}
			}
		}
	}
}

// Validate runs the wrapped extension's Validate method, if it has one.
// An Extensions value validates each member.
func (e *ExtensionBlock) Validate() error {
	if e == nil || e.Value == nil {
		return nil
	}
	if v, ok := e.Value.(interface{ Validate() error }); ok {
		return v.Validate()
	}
	return nil
}

// Extensions bundles several extension payloads into one <extension> block,
// e.g. an RGP restore plus a fee acknowledgement.
// RFC 5730 Section 2.7.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.7.3
type Extensions []interface{}

// MarshalXML encodes each member in order as a child of <extension>.
func (x Extensions) MarshalXML(enc *xml.Encoder, start xml.StartElement) error {
	if err := enc.EncodeToken(start); err != nil {
		return err
	}
	for _, v := range x {
		if v == nil {
			continue
		}
		if err := encodeUnwrapped(enc, v); err != nil {
			return err
		}
	}
	return enc.EncodeToken(start.End())
}

// Validate validates every member that implements Validate.
func (x Extensions) Validate() error {
	for _, v := range x {
		if val, ok := v.(interface{ Validate() error }); ok {
			if err := val.Validate(); err != nil {
				return err
			}
		}
	}
	return nil
}

// Validate checks the create command and any attached extension.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
func (d *DomainCreateType) Validate() error {
	if d.Create.Name == "" {
		return fmt.Errorf("domain create: name is required")
	}
	if d.Create.Period != nil && (d.Create.Period.Value < 1 || d.Create.Period.Value > 99) {
		return fmt.Errorf("domain create: period must be 1..99, got %d", d.Create.Period.Value)
	}
	if d.Create.AuthInfo == nil || d.Create.AuthInfo.Password == "" {
		return fmt.Errorf("domain create: authInfo is required (RFC 5731 Section 3.2.1, domain-1.0.xsd createType)")
	}
	if err := d.Create.NameServer.Validate(); err != nil {
		return fmt.Errorf("domain create: %w", err)
	}
	return d.Extension.Validate()
}

// DomainCreate represents a domain create command.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// Period and NameServer are pointers so that an unset value is omitted
// entirely; encoding/xml never omits a struct value, and an empty
// <domain:period/> or <domain:ns/> is rejected by the domain-1.0 schema.
type DomainCreate struct {
	Name       string      `xml:"name"`
	Period     *Period     `xml:"period,omitempty"`
	NameServer *NameServer `xml:"ns,omitempty"`
	Registrant string      `xml:"registrant,omitempty"`
	Contacts   []Contact   `xml:"contact,omitempty"`
	AuthInfo   *AuthInfo   `xml:"authInfo,omitempty"`
}

// PeriodUnit represents valid EPP period unit values.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
type PeriodUnit string

const (
	PeriodUnitYear  PeriodUnit = "y"
	PeriodUnitMonth PeriodUnit = "m"
)

// Period represents the period unit and value.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
type Period struct {
	Value int        `xml:",chardata"`
	Unit  PeriodUnit `xml:"unit,attr"`
}

// NameServer represents the <domain:ns> element.
// RFC 5731 Section 1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-1.1
//
// domain-1.0.xsd nsType is a choice: either one or more <hostObj> (references
// to host objects) or one or more <hostAttr> (host names with glue), never a
// mix of both in one element.
type NameServer struct {
	HostObject    []string        `xml:"hostObj,omitempty"`
	HostAttribute []HostAttribute `xml:"hostAttr,omitempty"`
}

// Validate enforces the hostObj/hostAttr choice.
func (n *NameServer) Validate() error {
	if n == nil {
		return nil
	}
	switch {
	case len(n.HostObject) > 0 && len(n.HostAttribute) > 0:
		return fmt.Errorf("domain ns: hostObj and hostAttr cannot be mixed (domain-1.0.xsd nsType is a choice)")
	case len(n.HostObject) == 0 && len(n.HostAttribute) == 0:
		return fmt.Errorf("domain ns: at least one hostObj or hostAttr is required")
	}
	for _, h := range n.HostAttribute {
		if h.HostName == "" {
			return fmt.Errorf("domain ns: hostAttr requires hostName")
		}
	}
	return nil
}

// HostAttribute represents attributes for a host for a domain.
type HostAttribute struct {
	HostName    string        `xml:"hostName"`
	HostAddress []HostAddress `xml:"hostAddr"`
}

// ContactType is the value of the "type" attribute on <domain:contact>.
// RFC 5731 Section 1.1 / domain-1.0.xsd contactAttrType: admin | billing | tech.
// Note: "billing" is part of the RFC 5731 schema, not a PANDI extension.
type ContactType string

const (
	ContactTypeAdmin   ContactType = "admin"
	ContactTypeBilling ContactType = "billing"
	ContactTypeTech    ContactType = "tech"
)

// Contact represents a contact for a domain.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
type Contact struct {
	Name string      `xml:",chardata"`
	Type ContactType `xml:"type,attr"`
}

func (d *DomainCreateType) SetDomain(domain string) {
	d.Create.Name = domain
}

// SetPeriod sets the registration period. Omit the call to let the server
// apply its default (RFC 5731 Section 3.2.1).
func (d *DomainCreateType) SetPeriod(period Period) {
	d.Create.Period = &period
}

func (d *DomainCreateType) SetRegistrant(registrant string) {
	d.Create.Registrant = registrant
}

func (d *DomainCreateType) AddContact(contact Contact) {
	d.Create.Contacts = append(d.Create.Contacts, contact)
}

func (d *DomainCreateType) SetAuthInfo(password string) {
	AuthInfo := AuthInfo{}
	AuthInfo.Password = password
	d.Create.AuthInfo = &AuthInfo
}

// AddHostObj adds a <domain:hostObj> (reference to an existing host object).
// RFC 5731 Section 1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-1.1
func (d *DomainCreateType) AddHostObj(host string) {
	if d.Create.NameServer == nil {
		d.Create.NameServer = &NameServer{}
	}
	d.Create.NameServer.HostObject = append(d.Create.NameServer.HostObject, host)
}

// AddHostAttr adds a <domain:hostAttr> (host name plus optional glue addresses).
// RFC 5731 Section 1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-1.1
func (d *DomainCreateType) AddHostAttr(host HostAttribute) {
	if d.Create.NameServer == nil {
		d.Create.NameServer = &NameServer{}
	}
	d.Create.NameServer.HostAttribute = append(d.Create.NameServer.HostAttribute, host)
}

// AddAddr adds a hostObj nameserver.
//
// Deprecated: the name is misleading (it does not add an address). Use AddHostObj.
func (d *DomainCreateType) AddAddr(host string) { d.AddHostObj(host) }

// AddHostObject adds a hostAttr nameserver.
//
// Deprecated: the name is misleading (it adds a hostAttr, not a hostObj). Use AddHostAttr.
func (d *DomainCreateType) AddHostObject(host HostAttribute) { d.AddHostAttr(host) }

// SetExtension attaches an extension payload (DNSSEC, Launch, etc.) to the command.
// The value must be a struct with proper XML namespace tags, e.g. DNSSECExtensionCreateType.
func (d *DomainCreateType) SetExtension(ext interface{}) {
	d.Extension = &ExtensionBlock{Value: ext}
}

// AddDnssec is a convenience wrapper for SetExtension with a DNSSEC create extension.
// RFC 5910 Section 5.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.2
func (d *DomainCreateType) AddDnssec(dnssec DNSSECExtensionCreateType) {
	d.SetExtension(dnssec)
}
