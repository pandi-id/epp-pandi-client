package frames

import "fmt"

// Reference: https://datatracker.ietf.org/doc/html/rfc5733#section-3.2.1
// ContactCreateType represents a contact create command.
type ContactCreateType struct {
	Create ContactCreate `xml:"urn:ietf:params:xml:ns:contact-1.0 command>create>create"`
}

// ContactCreate represents a contact create command.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
//
// Voice and Fax are pointers so an unset value is omitted instead of being
// emitted as an empty <contact:voice x=""/>.
type ContactCreate struct {
	ID         string       `xml:"id"`
	PostalInfo []PostalInfo `xml:"postalInfo"`
	Voice      *E164Type    `xml:"voice,omitempty"`
	Fax        *E164Type    `xml:"fax,omitempty"`
	Email      string       `xml:"email"`
	AuthInfo   *AuthInfo    `xml:"authInfo,omitempty"`
	Disclose   *Disclose    `xml:"disclose,omitempty"`
}

// PostalInfo represents postal information for a contact.
type PostalInfo struct {
	Name         string         `xml:"name"`
	Organization string         `xml:"org,omitempty"`
	Address      Address        `xml:"addr"`
	Type         PostalInfoType `xml:"type,attr"`
}

// Disclose represents the <contact:disclose> element that opts fields in or
// out of public disclosure.
// RFC 5733 Section 2.9: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.9
//
// Every child is an EMPTY element. Flag gives the direction: flag="1" means the
// listed elements MAY be disclosed, flag="0" means they MUST NOT be. Name, Org
// and Addr carry a type attribute ("int" or "loc") scoping them to one
// postalInfo entry. Use NewDisclose and the With* helpers.
type Disclose struct {
	Flag         bool                `xml:"flag,attr"`
	Name         *DiscloseTypedField `xml:"name,omitempty"`
	Organization *DiscloseTypedField `xml:"org,omitempty"`
	Address      *DiscloseTypedField `xml:"addr,omitempty"`
	Voice        *EmptyTag           `xml:"voice,omitempty"`
	Fax          *EmptyTag           `xml:"fax,omitempty"`
	Email        *EmptyTag           `xml:"email,omitempty"`
}

// DiscloseTypedField is an empty <name>, <org> or <addr> element inside
// <disclose> with a type attribute ("int" or "loc").
type DiscloseTypedField struct {
	Type PostalInfoType `xml:"type,attr"`
}

// NewDisclose starts a disclose policy; flag=true allows disclosure of the
// listed fields, flag=false forbids it.
func NewDisclose(flag bool) *Disclose { return &Disclose{Flag: flag} }

// WithName lists <name type="..."> in the policy.
func (d *Disclose) WithName(t PostalInfoType) *Disclose {
	d.Name = &DiscloseTypedField{Type: t}
	return d
}

// WithOrg lists <org type="..."> in the policy.
func (d *Disclose) WithOrg(t PostalInfoType) *Disclose {
	d.Organization = &DiscloseTypedField{Type: t}
	return d
}

// WithAddr lists <addr type="..."> in the policy.
func (d *Disclose) WithAddr(t PostalInfoType) *Disclose {
	d.Address = &DiscloseTypedField{Type: t}
	return d
}

// WithVoice lists <voice/> in the policy.
func (d *Disclose) WithVoice() *Disclose { d.Voice = Empty(); return d }

// WithFax lists <fax/> in the policy.
func (d *Disclose) WithFax() *Disclose { d.Fax = Empty(); return d }

// WithEmail lists <email/> in the policy.
func (d *Disclose) WithEmail() *Disclose { d.Email = Empty(); return d }

// Validate requires at least one listed element (RFC 5733 Section 2.9).
func (d *Disclose) Validate() error {
	if d == nil {
		return nil
	}
	if d.Name == nil && d.Organization == nil && d.Address == nil && d.Voice == nil && d.Fax == nil && d.Email == nil {
		return fmt.Errorf("contact disclose: at least one element must be listed (RFC 5733 Section 2.9)")
	}
	return nil
}

// PostalInfoType represents the type of a postal info.
type PostalInfoType string

// Constants representing postal info types.
const (
	PostalInfoLocal         PostalInfoType = "loc"
	PostalInfoInternational PostalInfoType = "int"
)

// Address represents a full address for postal information.
type Address struct {
	Street        []string `xml:"street,omitempty"`
	City          string   `xml:"city"`
	StateProvince string   `xml:"sp,omitempty"`
	PostalCode    string   `xml:"pc,omitempty"`
	CountryCode   string   `xml:"cc"`
}

// E164Type represents the E.164 numeric plan.
// see https://datatracker.ietf.org/doc/html/rfc5733#section-3.2.1
type E164Type struct {
	Value string `xml:",chardata"`
	X     string `xml:"x,attr,omitempty"`
}

// SetContactID sets the contact identifier.
func (c *ContactCreateType) SetContactID(id string) {
	c.Create.ID = id
}

// SetContactId sets the contact identifier.
//
// Deprecated: use SetContactID.
func (c *ContactCreateType) SetContactId(id string) { c.SetContactID(id) }

// Validate checks required elements and the disclose policy.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
func (c *ContactCreateType) Validate() error {
	if c.Create.ID == "" {
		return fmt.Errorf("contact create: id is required")
	}
	if len(c.Create.PostalInfo) == 0 {
		return fmt.Errorf("contact create: at least one postalInfo is required")
	}
	if c.Create.Email == "" {
		return fmt.Errorf("contact create: email is required")
	}
	if len(c.Create.PostalInfo) > 2 {
		return fmt.Errorf("contact create: at most two postalInfo entries (one int, one loc) are allowed")
	}
	if c.Create.AuthInfo == nil || c.Create.AuthInfo.Password == "" {
		return fmt.Errorf("contact create: authInfo is required (RFC 5733 Section 3.2.1, contact-1.0.xsd createType)")
	}
	return c.Create.Disclose.Validate()
}

func (c *ContactCreateType) SetAuthInfo(password string) {
	c.Create.AuthInfo = &AuthInfo{Password: password}
}
func (c *ContactCreateType) SetEmail(email string) {
	c.Create.Email = email
}
func (c *ContactCreateType) AddVoice(voice E164Type) {
	c.Create.Voice = &voice
}
func (c *ContactCreateType) AddFax(fax E164Type) {
	c.Create.Fax = &fax
}

// add postal info
func (c *ContactCreateType) AddPostalInfo(postal PostalInfo) {
	c.Create.PostalInfo = append(c.Create.PostalInfo, postal)
}

// SetDisclose attaches a disclose policy (see NewDisclose).
func (c *ContactCreateType) SetDisclose(d *Disclose) {
	c.Create.Disclose = d
}

// AddDisclose attaches a disclose policy by value.
//
// Deprecated: use SetDisclose with NewDisclose.
func (c *ContactCreateType) AddDisclose(disclose Disclose) {
	c.Create.Disclose = &disclose
}
