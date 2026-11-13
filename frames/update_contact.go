package frames

// ContactStatusType represents contact status types.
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

// ContactUpdateType represents a contact update command.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
type ContactUpdateType struct {
	Update ContactUpdate `xml:"urn:ietf:params:xml:ns:contact-1.0 command>update>update"`
}

// ContactUpdate represents a contact update command.
type ContactUpdate struct {
	Name   string            `xml:"id"`
	Add    *ContactAddRemove `xml:"add,omitempty"`
	Remove *ContactAddRemove `xml:"rem,omitempty"`
	Change *ContactChange    `xml:"chg,omitempty"`
}

// ContactAddRemove represents the fields that holds data to add or remove for a contact.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
type ContactAddRemove struct {
	Status []ContactStatus `xml:"status,omitempty"`
}

// ContactStatus represents statuses for a contact.
type ContactStatus struct {
	Status            string            `xml:",chardata"`
	ContactStatusType ContactStatusType `xml:"s,attr"`
	Language          string            `xml:"lang,attr,omitempty"`
}

// ContactChange represents the data that may be changed while updating a contact.
// RFC 5733 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.5
type ContactChange struct {
	PostalInfo []PostalInfo `xml:"postalInfo,omitempty"`
	Voice      *E164Type    `xml:"voice,omitempty"`
	Fax        *E164Type    `xml:"fax,omitempty"`
	Email      string       `xml:"email,omitempty"`
	AuthInfo   *AuthInfo    `xml:"authInfo,omitempty"`
	Disclose   *Disclose    `xml:"disclose,omitempty"`
}

func (c *ContactUpdateType) SetContactId(id string) {
	c.Update.Name = id
}

func (c *ContactUpdateType) ChangeAuthInfo(password string) {
	if c.Update.Change == nil {
		c.Update.Change = &ContactChange{}
	}
	c.Update.Change.AuthInfo = &AuthInfo{Password: password}
}

func (c *ContactUpdateType) ChangeEmail(email string) {
	if c.Update.Change == nil {
		c.Update.Change = &ContactChange{}
	}
	c.Update.Change.Email = email
}

func (c *ContactUpdateType) ChangeVoice(voice E164Type) {
	if c.Update.Change == nil {
		c.Update.Change = &ContactChange{}
	}
	c.Update.Change.Voice = &voice
}

func (c *ContactUpdateType) ChangeFax(fax E164Type) {
	if c.Update.Change == nil {
		c.Update.Change = &ContactChange{}
	}
	c.Update.Change.Fax = &fax
}

func (c *ContactUpdateType) ChangePostalInfo(postal PostalInfo) {
	if c.Update.Change == nil {
		c.Update.Change = &ContactChange{}
	}
	c.Update.Change.PostalInfo = append(c.Update.Change.PostalInfo, postal)
}

func (c *ContactUpdateType) ChangeDisclose(disclose Disclose) {
	if c.Update.Change == nil {
		c.Update.Change = &ContactChange{}
	}
	c.Update.Change.Disclose = &disclose
}

func (c *ContactUpdateType) AddStatus(status ContactStatus) {
	if c.Update.Add == nil {
		c.Update.Add = &ContactAddRemove{}
	}
	c.Update.Add.Status = append(c.Update.Add.Status, status)
}

func (c *ContactUpdateType) RemoveStatus(status ContactStatus) {
	if c.Update.Remove == nil {
		c.Update.Remove = &ContactAddRemove{}
	}
	c.Update.Remove.Status = append(c.Update.Remove.Status, status)
}
