package frames

// ContactStatusType represents the possible status values for a contact object.
// RFC 5733 Section 2.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.2
type ContactStatusType string

const (
	ContactStatusClientDeleteProhibited   ContactStatusType = "clientDeleteProhibited"
	ContactStatusClientTransferProhibited ContactStatusType = "clientTransferProhibited"
	ContactStatusClientUpdateProhibited   ContactStatusType = "clientUpdateProhibited"
	ContactStatusLinked                   ContactStatusType = "linked"
	ContactStatusOk                       ContactStatusType = "ok"
	ContactStatusPendingCreate            ContactStatusType = "pendingCreate"
	ContactStatusPendingDelete            ContactStatusType = "pendingDelete"
	ContactStatusPendingTransfer          ContactStatusType = "pendingTransfer"
	ContactStatusPendingUpdate            ContactStatusType = "pendingUpdate"
	ContactStatusServerDeleteProhibited   ContactStatusType = "serverDeleteProhibited"
	ContactStatusServerTransferProhibited ContactStatusType = "serverTransferProhibited"
	ContactStatusServerUpdateProhibited   ContactStatusType = "serverUpdateProhibited"
)

// ContactUpdateType represents an EPP <update> command for contact objects.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
type ContactUpdateType struct {
	Update ContactUpdate `xml:"urn:ietf:params:xml:ns:contact-1.0 command>update>update"`
}

// ContactUpdate holds the body of a contact update command.
type ContactUpdate struct {
	Name   string            `xml:"id"`
	Add    *ContactAddRemove `xml:"add,omitempty"`
	Remove *ContactAddRemove `xml:"rem,omitempty"`
	Change *ContactChange    `xml:"chg,omitempty"`
}

// ContactAddRemove carries status values to add or remove from the contact.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
type ContactAddRemove struct {
	Status []ContactStatus `xml:"status,omitempty"`
}

// ContactStatus represents a <contact:status> element.
// RFC 5733 Section 2.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-2.2
type ContactStatus struct {
	Status            string            `xml:",chardata"`
	ContactStatusType ContactStatusType `xml:"s,attr"`
	Language          string            `xml:"lang,attr,omitempty"`
}

// ContactChange carries field changes for the <chg> block.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
type ContactChange struct {
	PostalInfo []PostalInfo `xml:"postalInfo,omitempty"`
	Voice      *E164Type    `xml:"voice,omitempty"`
	Fax        *E164Type    `xml:"fax,omitempty"`
	Email      string       `xml:"email,omitempty"`
	AuthInfo   *AuthInfo    `xml:"authInfo,omitempty"`
	Disclose   *Disclose    `xml:"disclose,omitempty"`
}

// SetContactID sets the contact ID being updated.
func (c *ContactUpdateType) SetContactID(id string) {
	c.Update.Name = id
}

// SetContactId is an alias kept for backwards compatibility.
//
// Deprecated: use SetContactID.
func (c *ContactUpdateType) SetContactId(id string) {
	c.SetContactID(id)
}

// ChangeAuthInfo sets a new authInfo password in the <chg> block.
func (c *ContactUpdateType) ChangeAuthInfo(password string) {
	c.ensureChange()
	c.Update.Change.AuthInfo = &AuthInfo{Password: password}
}

// ChangeEmail sets a new email address in the <chg> block.
func (c *ContactUpdateType) ChangeEmail(email string) {
	c.ensureChange()
	c.Update.Change.Email = email
}

// ChangeVoice sets a new voice phone number in the <chg> block.
func (c *ContactUpdateType) ChangeVoice(voice E164Type) {
	c.ensureChange()
	v := voice
	c.Update.Change.Voice = &v
}

// ChangeFax sets a new fax phone number in the <chg> block.
func (c *ContactUpdateType) ChangeFax(fax E164Type) {
	c.ensureChange()
	v := fax
	c.Update.Change.Fax = &v
}

// ChangePostalInfo appends a postal info entry to the <chg> block.
func (c *ContactUpdateType) ChangePostalInfo(postal PostalInfo) {
	c.ensureChange()
	c.Update.Change.PostalInfo = append(c.Update.Change.PostalInfo, postal)
}

// ChangeDisclose sets a new disclose policy in the <chg> block.
func (c *ContactUpdateType) ChangeDisclose(disclose Disclose) {
	c.ensureChange()
	d := disclose
	c.Update.Change.Disclose = &d
}

// AddStatus appends a status to the <add> block.
func (c *ContactUpdateType) AddStatus(status ContactStatus) {
	if c.Update.Add == nil {
		c.Update.Add = &ContactAddRemove{}
	}
	c.Update.Add.Status = append(c.Update.Add.Status, status)
}

// RemoveStatus appends a status to the <rem> block.
func (c *ContactUpdateType) RemoveStatus(status ContactStatus) {
	if c.Update.Remove == nil {
		c.Update.Remove = &ContactAddRemove{}
	}
	c.Update.Remove.Status = append(c.Update.Remove.Status, status)
}

func (c *ContactUpdateType) ensureChange() {
	if c.Update.Change == nil {
		c.Update.Change = &ContactChange{}
	}
}
