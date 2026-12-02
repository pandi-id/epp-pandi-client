package frames

import "fmt"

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
// ContactTransferType implements the EPP <transfer> command for contact objects.
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
//
// The op attribute (request, query, approve, reject, cancel) lives on the
// <transfer> element of the EPP command, not on <contact:transfer>, and is
// REQUIRED by epp-1.0.xsd.
type ContactTransferType struct {
	Command ContactTransferCommand `xml:"command>transfer"`
}

// ContactTransferCommand is <transfer op="..."> wrapping <contact:transfer>.
type ContactTransferCommand struct {
	Transfer  ContactTransfer `xml:"urn:ietf:params:xml:ns:contact-1.0 transfer"`
	Operation TransferOp      `xml:"op,attr"`
}

// ContactTransfer is the <contact:transfer> body: id and, for request/query,
// the authInfo that proves authorization.
type ContactTransfer struct {
	Name     string    `xml:"id"`
	AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}

// NewContactTransfer builds a transfer command for the given operation.
func NewContactTransfer(op TransferOp, contactID, authInfo string) *ContactTransferType {
	t := &ContactTransferType{}
	t.SetOperation(op)
	t.SetContactID(contactID)
	if authInfo != "" {
		t.SetAuthInfo(authInfo)
	}
	return t
}

// SetOperation sets the op attribute.
func (c *ContactTransferType) SetOperation(op TransferOp) { c.Command.Operation = op }

// SetContactID sets the contact identifier.
func (c *ContactTransferType) SetContactID(id string) { c.Command.Transfer.Name = id }

// SetAuthInfo sets the authorization password.
func (c *ContactTransferType) SetAuthInfo(password string) {
	c.Command.Transfer.AuthInfo = &AuthInfo{Password: password}
}

// Validate requires id and op; request also requires authInfo (RFC 5733
// Section 3.2.4). For query authInfo is optional (RFC 5733 Section 3.1.3).
func (c *ContactTransferType) Validate() error {
	if c.Command.Transfer.Name == "" {
		return fmt.Errorf("contact transfer: id is required")
	}
	switch c.Command.Operation {
	case TransferOpRequest:
		if c.Command.Transfer.AuthInfo == nil || c.Command.Transfer.AuthInfo.Password == "" {
			return fmt.Errorf("contact transfer: authInfo is required for op=%s (RFC 5733 Section 3.2.4)", c.Command.Operation)
		}
	case TransferOpQuery, TransferOpApprove, TransferOpReject, TransferOpCancel:
	default:
		return fmt.Errorf("contact transfer: op must be request, query, approve, reject or cancel")
	}
	return nil
}
