package frames

// Reference: https://datatracker.ietf.org/doc/html/rfc5733
// ContactCheckType represents a contact check command.
type ContactCheckType struct {
	Check ContactCheck `xml:"urn:ietf:params:xml:ns:contact-1.0 command>check>check"`
}

// ContactCheck represents a check for contact(s).
type ContactCheck struct {
	Names []string `xml:"id"`
}

func (c *ContactCheckType) SetMultiContact(contacts []string) {
	c.Check.Names = contacts
}

// ContactInfoType represents a contact info command.
type ContactInfoType struct {
	Info ContactInfo `xml:"urn:ietf:params:xml:ns:contact-1.0 command>info>info"`
}

// ContactInfo represents a contact info command.
type ContactInfo struct {
	Name     string    `xml:"id"`
	AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}

// AuthInfo represents authentication information used when transferring domain.
//
// Null is used in a domain <update><chg> to remove existing authorization
// information (RFC 5731 Section 3.2.5: "<domain:null/>").
type AuthInfo struct {
	Password  string    `xml:"pw,omitempty"`
	Extension string    `xml:"ext,omitempty"`
	Null      *EmptyTag `xml:"null,omitempty"`
}

// NullAuthInfo returns an <authInfo><null/></authInfo> value that clears the
// stored authorization information in a domain update.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
func NullAuthInfo() *AuthInfo { return &AuthInfo{Null: Empty()} }

func (c *ContactInfoType) SetContact(contactId string) {
	c.Info.Name = contactId
}
func (c *ContactInfoType) SetAuthInfo(password string) {
	c.Info.AuthInfo = &AuthInfo{Password: password}
}

// ContactDeleteType represents a contact delete command.
type ContactDeleteType struct {
	Delete ContactDelete `xml:"urn:ietf:params:xml:ns:contact-1.0 command>delete>delete"`
}

// ContactDelete represents a contact delete command.
type ContactDelete struct {
	Name string `xml:"id"`
}

// SetContactID sets the contact identifier to delete.
func (c *ContactDeleteType) SetContactID(id string) {
	c.Delete.Name = id
}

// SetContactId sets the contact identifier to delete.
//
// Deprecated: use SetContactID.
func (c *ContactDeleteType) SetContactId(id string) { c.SetContactID(id) }

/**
Transfer Contact
*/
// ContactTransferType represents a contact transfer command.
type ContactTransferType struct {
	Transfer ContactTransfer `xml:"urn:ietf:params:xml:ns:contact-1.0 command>transfer>transfer"`
}

// ContactTransfer represents a contact transfer command.
type ContactTransfer struct {
	Name     string    `xml:"id"`
	AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}
