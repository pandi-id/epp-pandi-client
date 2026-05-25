package frames

// ContactCreateType represents an EPP <create> command for contact objects.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
//
// Required elements: id, postalInfo, email, authInfo. PostalInfo MUST contain
// at least one entry; servers typically accept up to two — one with type="int"
// (ASCII / internationalised) and one with type="loc" (local script).
type ContactCreateType struct {
	Create ContactCreate `xml:"urn:ietf:params:xml:ns:contact-1.0 command>create>create"`
}

// ContactCreate holds the body of a contact create command.
type ContactCreate struct {
	ID         string       `xml:"id"`
	PostalInfo []PostalInfo `xml:"postalInfo"`
	Voice      *E164Type    `xml:"voice,omitempty"`
	Fax        *E164Type    `xml:"fax,omitempty"`
	Email      string       `xml:"email"`
	AuthInfo   *AuthInfo    `xml:"authInfo,omitempty"`
	Disclose   *Disclose    `xml:"disclose,omitempty"`
}

// PostalInfo represents the <contact:postalInfo> element with its type attribute.
// RFC 5733 Section 2.6: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.6
type PostalInfo struct {
	Name         string         `xml:"name"`
	Organization string         `xml:"org,omitempty"`
	Address      Address        `xml:"addr"`
	Type         PostalInfoType `xml:"type,attr"`
}

// Disclose represents the <contact:disclose> element used to opt fields in or
// out of public disclosure.
// RFC 5733 Section 2.9: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.9
//
// Each child element is an EMPTY tag (no character content). Flag indicates
// the toggle direction:
//
//	flag="1" — the listed elements MAY be disclosed
//	flag="0" — the listed elements MUST NOT be disclosed
//
// Name/Org/Address each carry a type attribute ("int" or "loc") to scope the
// disclosure to the corresponding postalInfo entry.
type Disclose struct {
	Flag         bool                 `xml:"flag,attr"`
	Name         *DiscloseTypedField  `xml:"name,omitempty"`
	Organization *DiscloseTypedField  `xml:"org,omitempty"`
	Address      *DiscloseTypedField  `xml:"addr,omitempty"`
	Voice        *EmptyTag            `xml:"voice,omitempty"`
	Fax          *EmptyTag            `xml:"fax,omitempty"`
	Email        *EmptyTag            `xml:"email,omitempty"`
}

// DiscloseTypedField represents an empty <name|org|addr> element inside <disclose>
// with a "type" attribute scoping it to one postalInfo entry ("int" or "loc").
type DiscloseTypedField struct {
	Type PostalInfoType `xml:"type,attr"`
}

// InternationalOrLocalType represents a value with an optional type attribute.
// Retained for callers that previously consumed this name; new code should use
// PostalInfo for postal entries and DiscloseTypedField for <disclose> children.
type InternationalOrLocalType struct {
	Value string         `xml:",chardata"`
	Type  PostalInfoType `xml:"type,attr"`
}

// PostalInfoType identifies whether a postalInfo entry is in international
// (ASCII) or local-script form.
// RFC 5733 Section 2.6: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.6
type PostalInfoType string

const (
	PostalInfoLocal         PostalInfoType = "loc"
	PostalInfoInternational PostalInfoType = "int"
)

// Address represents a postal address inside a postalInfo entry.
// RFC 5733 Section 2.6: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.6
//
// CountryCode MUST be a two-letter ISO 3166-1 alpha-2 code.
type Address struct {
	Street        []string `xml:"street,omitempty"`
	City          string   `xml:"city"`
	StateProvince string   `xml:"sp,omitempty"`
	PostalCode    string   `xml:"pc,omitempty"`
	CountryCode   string   `xml:"cc"`
}

// E164Type represents a phone or fax number in E.164 numeric-plan form.
// RFC 5733 Section 2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.5
//
// Value is the dotted "+CC.NUMBER" form. X is an optional extension number.
type E164Type struct {
	Value string `xml:",chardata"`
	X     string `xml:"x,attr,omitempty"`
}

// SetContactID sets the contact ID for the create command.
func (c *ContactCreateType) SetContactID(id string) {
	c.Create.ID = id
}

// SetContactId is an alias kept for backwards compatibility.
//
// Deprecated: use SetContactID.
func (c *ContactCreateType) SetContactId(id string) {
	c.SetContactID(id)
}

// SetAuthInfo sets the authInfo password for the contact.
func (c *ContactCreateType) SetAuthInfo(password string) {
	c.Create.AuthInfo = &AuthInfo{Password: password}
}

// SetEmail sets the contact email address.
func (c *ContactCreateType) SetEmail(email string) {
	c.Create.Email = email
}

// AddVoice sets the contact voice phone number.
func (c *ContactCreateType) AddVoice(voice E164Type) {
	v := voice
	c.Create.Voice = &v
}

// AddFax sets the contact fax phone number.
func (c *ContactCreateType) AddFax(fax E164Type) {
	v := fax
	c.Create.Fax = &v
}

// AddPostalInfo appends a postal info entry. Servers typically accept one
// "int" and one "loc" entry per contact.
func (c *ContactCreateType) AddPostalInfo(postal PostalInfo) {
	c.Create.PostalInfo = append(c.Create.PostalInfo, postal)
}

// AddDisclose attaches a disclose policy to the contact.
func (c *ContactCreateType) AddDisclose(disclose Disclose) {
	d := disclose
	c.Create.Disclose = &d
}
