package frames

// ContactCheckType represents an EPP <check> command for contact objects.
// RFC 5733 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.1
//
// The server responds with availability information for each contact identifier.
type ContactCheckType struct {
	Check ContactCheck `xml:"urn:ietf:params:xml:ns:contact-1.0 command>check>check"`
}

// ContactCheck holds the list of contact IDs to be checked.
type ContactCheck struct {
	Names []string `xml:"id"`
}

// SetMultiContact sets the contact IDs to be checked.
func (c *ContactCheckType) SetMultiContact(contacts []string) {
	c.Check.Names = contacts
}

// ContactInfoType represents an EPP <info> command for contact objects.
// RFC 5733 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.2
//
// Queries detailed information about a contact. AuthInfo may be supplied to
// authorise access to sensitive fields by non-sponsoring registrars.
type ContactInfoType struct {
	Info ContactInfo `xml:"urn:ietf:params:xml:ns:contact-1.0 command>info>info"`
}

// ContactInfo holds the contact ID and optional authentication info for an info query.
type ContactInfo struct {
	Name     string    `xml:"id"`
	AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}

// AuthInfo represents the <authInfo> element used to authorise transfers and
// privileged info queries.
// RFC 5731 Section 2.6: https://www.rfc-editor.org/rfc/rfc5731.html#section-2.6
// RFC 5733 Section 2.7: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.7
type AuthInfo struct {
	Password  string `xml:"pw,omitempty"`
	Extension string `xml:"ext,omitempty"`
}

// SetContact sets the contact ID to be queried.
func (c *ContactInfoType) SetContact(contactID string) {
	c.Info.Name = contactID
}

// SetAuthInfo sets the password used to authorise the info query.
func (c *ContactInfoType) SetAuthInfo(password string) {
	c.Info.AuthInfo = &AuthInfo{Password: password}
}

// ContactDeleteType represents an EPP <delete> command for contact objects.
// RFC 5733 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.2
//
// The server rejects the delete if the contact is linked to any other object
// (typically a domain) — RFC 5733 result code 2305.
type ContactDeleteType struct {
	Delete ContactDelete `xml:"urn:ietf:params:xml:ns:contact-1.0 command>delete>delete"`
}

// ContactDelete holds the contact ID to be deleted.
type ContactDelete struct {
	Name string `xml:"id"`
}

// SetContactID sets the contact ID to be deleted.
func (c *ContactDeleteType) SetContactID(id string) {
	c.Delete.Name = id
}

// SetContactId is a Go-idiomatic alias kept for backwards compatibility.
//
// Deprecated: use SetContactID.
func (c *ContactDeleteType) SetContactId(id string) {
	c.SetContactID(id)
}

// ContactTransferType represents an EPP <transfer> command for contact objects.
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
//
// The op attribute on the parent <transfer> element selects request/query/approve/
// reject/cancel; it is set on the wrapping command, not on this type.
type ContactTransferType struct {
	Transfer ContactTransfer `xml:"urn:ietf:params:xml:ns:contact-1.0 command>transfer>transfer"`
}

// ContactTransfer holds the contact ID and authInfo for a transfer operation.
type ContactTransfer struct {
	Name     string    `xml:"id"`
	AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}
