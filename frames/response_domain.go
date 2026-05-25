package frames

import "time"

// DomainChekDataType wraps the <domain:chkData> response element.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
//
// Note: the type name "Chek" preserves the public API; future renames should
// preserve backwards compatibility via an alias.
type DomainChekDataType struct {
	CheckData DomainCheckData `xml:"urn:ietf:params:xml:ns:domain-1.0 chkData"`
}

// DomainCheckData contains one <domain:cd> entry per queried domain.
type DomainCheckData struct {
	CheckDomain []CheckType `xml:"cd"`
}

// DomainCreateDataType wraps the <domain:creData> response element.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
type DomainCreateDataType struct {
	CreateData DomainCreateData `xml:"urn:ietf:params:xml:ns:domain-1.0 creData"`
}

// DomainCreateData contains the name, creation date, and expiry of a newly created domain.
type DomainCreateData struct {
	Name       string    `xml:"name"`
	CreateDate time.Time `xml:"crDate"`
	ExpireDate time.Time `xml:"exDate"`
}

// DomainTransferStatusType represents the possible domain transfer status values.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
type DomainTransferStatusType string

const (
	DomainTransferClientApproved  DomainTransferStatusType = "clientApproved"
	DomainTransferClientCancelled DomainTransferStatusType = "clientCancelled"
	DomainTransferClientRejected  DomainTransferStatusType = "clientRejected"
	DomainTransferPending         DomainTransferStatusType = "pending"
	DomainTransferServerApproved  DomainTransferStatusType = "serverApproved"
	DomainTransferServerCancelled DomainTransferStatusType = "serverCancelled"
)

// DomainTransferDataType wraps the <domain:trnData> response element.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
type DomainTransferDataType struct {
	TransferData DomainTransferData `xml:"urn:ietf:params:xml:ns:domain-1.0 trnData"`
}

// DomainTransferData contains the audit trail for a domain transfer.
//
// Dates are kept as strings here because some registries emit non-RFC-3339
// timestamps in transfer responses; callers can parse on demand if needed.
type DomainTransferData struct {
	Name           string                   `xml:"name"`
	TransferStatus DomainTransferStatusType `xml:"trStatus"`
	RequestingID   string                   `xml:"reID"`
	RequestingDate string                   `xml:"reDate"`
	ActingID       string                   `xml:"acID"`
	ActingDate     string                   `xml:"acDate"`
	ExpireDate     string                   `xml:"exDate,omitempty"`
}

// DomainRenewDataType wraps the <domain:renData> response element.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
type DomainRenewDataType struct {
	RenewData DomainRenewData `xml:"urn:ietf:params:xml:ns:domain-1.0 renData"`
}

// DomainRenewData contains the domain name and new expiry after a renewal.
type DomainRenewData struct {
	Name       string    `xml:"name"`
	ExpireDate time.Time `xml:"exDate"`
}

// DomainInfoDataType wraps the <domain:infData> response element.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
type DomainInfoDataType struct {
	InfoData DomainInfoData `xml:"urn:ietf:params:xml:ns:domain-1.0 infData"`
}

// DomainInfoData contains the full domain record returned by an info query.
//
// Optional fields are pointers so a missing element in the response is
// distinguishable from a zero/empty value.
type DomainInfoData struct {
	Name         string         `xml:"name"`
	ROID         string         `xml:"roid"`
	Status       []DomainStatus `xml:"status,omitempty"`
	Registrant   string         `xml:"registrant,omitempty"`
	Contact      []Contact      `xml:"contact,omitempty"`
	NameServer   *NameServer    `xml:"ns,omitempty"`
	Host         []string       `xml:"host,omitempty"`
	ClientID     string         `xml:"clID"`
	CreateID     string         `xml:"crID,omitempty"`
	CreateDate   *time.Time     `xml:"crDate,omitempty"`
	UpdateID     string         `xml:"upID,omitempty"`
	UpdateDate   *time.Time     `xml:"upDate,omitempty"`
	ExpireDate   *time.Time     `xml:"exDate,omitempty"`
	TransferDate *time.Time     `xml:"trDate,omitempty"`
	AuthInfo     *AuthInfo      `xml:"authInfo,omitempty"`
}
