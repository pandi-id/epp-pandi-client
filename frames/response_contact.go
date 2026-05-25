package frames

import "time"

// ContactCheckDataType wraps the <contact:chkData> response element.
// RFC 5733 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.1
type ContactCheckDataType struct {
	CheckData ContactCheckData `xml:"urn:ietf:params:xml:ns:contact-1.0 chkData"`
}

// ContactCheckData contains one <contact:cd> per queried contact.
type ContactCheckData struct {
	Name []CheckContact `xml:"cd"`
}

// CheckContact represents the availability result for a single contact.
type CheckContact struct {
	Name   CheckName `xml:"id"`
	Reason string    `xml:"reason,omitempty"`
}

// ContactCreateDataType wraps the <contact:creData> response element.
// RFC 5733 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.1
type ContactCreateDataType struct {
	CreateData ContactCreateData `xml:"urn:ietf:params:xml:ns:contact-1.0 creData"`
}

// ContactCreateData contains the ID and creation date of a newly created contact.
type ContactCreateData struct {
	Name       string    `xml:"id"`
	CreateDate time.Time `xml:"crDate"`
}

// ContactInfoDataType wraps the <contact:infData> response element.
// RFC 5733 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.1.2
type ContactInfoDataType struct {
	InfoData ContactInfoData `xml:"urn:ietf:params:xml:ns:contact-1.0 infData"`
}

// ContactInfoData contains the full contact record returned by an info query.
//
// Optional fields (Voice, Fax, AuthInfo, Disclose, UpdateDate, TransferDate)
// are pointers so a missing element in the response is distinguishable from
// an empty/zero value. Sensitive fields are typically only returned to the
// sponsoring registrar.
type ContactInfoData struct {
	Name         string          `xml:"id"`
	ROID         string          `xml:"roid"`
	Status       []ContactStatus `xml:"status"`
	PostalInfo   []PostalInfo    `xml:"postalInfo"`
	Voice        *E164Type       `xml:"voice,omitempty"`
	Fax          *E164Type       `xml:"fax,omitempty"`
	Email        string          `xml:"email"`
	ClientID     string          `xml:"clID"`
	CreateID     string          `xml:"crID"`
	CreateDate   time.Time       `xml:"crDate"`
	UpdateID     string          `xml:"upID,omitempty"`
	UpdateDate   *time.Time      `xml:"upDate,omitempty"`
	TransferDate *time.Time      `xml:"trDate,omitempty"`
	AuthInfo     *AuthInfo       `xml:"authInfo,omitempty"`
	Disclose     *Disclose       `xml:"disclose,omitempty"`
}

// ContactTransferStatusType represents the possible transfer status values.
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
type ContactTransferStatusType string

const (
	ContactTransferClientApproved  ContactTransferStatusType = "clientApproved"
	ContactTransferClientCancelled ContactTransferStatusType = "clientCancelled"
	ContactTransferClientRejected  ContactTransferStatusType = "clientRejected"
	ContactTransferPending         ContactTransferStatusType = "pending"
	ContactTransferServerApproved  ContactTransferStatusType = "serverApproved"
	ContactTransferServerCancelled ContactTransferStatusType = "serverCancelled"
)

// ContactTransferDataType wraps the <contact:trnData> response element.
// RFC 5733 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.4
type ContactTransferDataType struct {
	TransferData ContactTransferData `xml:"urn:ietf:params:xml:ns:contact-1.0 trnData"`
}

// ContactTransferData contains the status and audit info for a contact transfer.
type ContactTransferData struct {
	Name           string                    `xml:"id"`
	TransferStatus ContactTransferStatusType `xml:"trStatus"`
	RequestingID   string                    `xml:"reID"`
	RequestingDate time.Time                 `xml:"reDate"`
	ActingID       string                    `xml:"acID"`
	ActingDate     time.Time                 `xml:"acDate"`
}
