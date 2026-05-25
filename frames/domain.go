package frames

import "time"

// DomainCheckType represents an EPP <check> command for domain objects.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
//
// The optional Extension field carries a launch check extension when performing
// a claims check during launch phases. Use LaunchCheckExtensionType as the value.
type DomainCheckType struct {
	Check     DomainCheck     `xml:"urn:ietf:params:xml:ns:domain-1.0 command>check>check"`
	Extension *ExtensionBlock `xml:"command>extension,omitempty"`
}

// DomainCheck represents a check for domain(s).
type DomainCheck struct {
	Names []string `xml:"name"`
}

func (d *DomainCheckType) SetMultiDomain(domains []string) {
	d.Check.Names = domains
}

// SetExtension attaches an extension payload (e.g. LaunchCheckExtensionType) to the check command.
func (d *DomainCheckType) SetExtension(ext interface{}) {
	d.Extension = &ExtensionBlock{Value: ext}
}

// DomainInfoType represents an EPP <info> command for domain objects.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
type DomainInfoType struct {
	Info DomainInfo `xml:"urn:ietf:params:xml:ns:domain-1.0 command>info>info"`
}

// DomainInfo holds the body of a domain info command.
type DomainInfo struct {
	Name     DomainInfoName `xml:"name"`
	AuthInfo *AuthInfo      `xml:"authInfo,omitempty"`
}

// DomainInfoName carries the domain name with an optional hosts attribute
// controlling which nameservers/hosts the server includes in the response.
type DomainInfoName struct {
	Name  string          `xml:",chardata"`
	Hosts DomainHostsType `xml:"hosts,attr,omitempty"`
}

// DomainHostsType controls which nameserver/host records appear in an info response.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
type DomainHostsType string

const (
	DomainHostsAll  DomainHostsType = "all"
	DomainHostsDel  DomainHostsType = "del"
	DomainHostsNone DomainHostsType = "none"
	DomainHostsSub  DomainHostsType = "sub"
)

// SetDomain sets the domain name to be queried.
func (d *DomainInfoType) SetDomain(domain string) {
	d.Info.Name.Name = domain
}

// SetAuthInfo sets the authInfo password used to authorise the info query.
func (d *DomainInfoType) SetAuthInfo(password string) {
	d.Info.AuthInfo = &AuthInfo{Password: password}
}

// DomainRenewType represents an EPP <renew> command for domain objects.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
type DomainRenewType struct {
	Renew DomainRenew `xml:"urn:ietf:params:xml:ns:domain-1.0 command>renew>renew"`
}

// DomainRenew holds the body of a renew command. curExpDate MUST match the
// server's current expiry to prevent accidental double-renewal.
type DomainRenew struct {
	Name       string    `xml:"name"`
	ExpireDate time.Time `xml:"curExpDate"`
	Period     Period    `xml:"period,omitempty"`
}

// SetDomain sets the domain name being renewed.
func (d *DomainRenewType) SetDomain(domain string) {
	d.Renew.Name = domain
}

// SetExpDate sets the current expiry date (curExpDate) that the renew must match.
func (d *DomainRenewType) SetExpDate(exp time.Time) {
	d.Renew.ExpireDate = exp
}

// SetPeriod sets how long to extend the registration by.
func (d *DomainRenewType) SetPeriod(period Period) {
	d.Renew.Period = period
}

// DomainDeleteType represents an EPP <delete> command for domain objects.
// RFC 5731 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.2
type DomainDeleteType struct {
	Delete DomainDelete `xml:"urn:ietf:params:xml:ns:domain-1.0 command>delete>delete"`
}

// DomainDelete holds the body of a delete command.
type DomainDelete struct {
	Name string `xml:"name"`
}

// SetDomain sets the domain name being deleted.
func (d *DomainDeleteType) SetDomain(domain string) {
	d.Delete.Name = domain
}

// TransferOp represents the valid values for the EPP <transfer> op attribute.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
type TransferOp string

const (
	TransferOpRequest TransferOp = "request"
	TransferOpQuery   TransferOp = "query"
	TransferOpApprove TransferOp = "approve"
	TransferOpReject  TransferOp = "reject"
	TransferOpCancel  TransferOp = "cancel"
)

// DomainTransferTypeCommand represents an EPP <transfer> command for domain objects.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
type DomainTransferTypeCommand struct {
	Command DomainTransferType `xml:"command>transfer"`
}

// DomainTransferType wraps <domain:transfer> with the op attribute that selects
// the transfer sub-operation (request/query/approve/reject/cancel).
type DomainTransferType struct {
	Transfer  DomainTransfer `xml:"urn:ietf:params:xml:ns:domain-1.0 transfer"`
	Operation TransferOp     `xml:"op,attr"`
}

// DomainTransfer holds the body of a transfer command. AuthInfo is required
// for op="request" and ignored for the other sub-operations.
type DomainTransfer struct {
	Name     string    `xml:"name"`
	Period   Period    `xml:"period,omitempty"`
	AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}

// SetDomain sets the domain name to be transferred.
func (d *DomainTransferTypeCommand) SetDomain(domain string) {
	d.Command.Transfer.Name = domain
}

// SetAuthInfo sets the authInfo password used to authorise a transfer request.
func (d *DomainTransferTypeCommand) SetAuthInfo(password string) {
	d.Command.Transfer.AuthInfo = &AuthInfo{Password: password}
}

// SetPeriod sets the registration extension period applied on transfer approval.
func (d *DomainTransferTypeCommand) SetPeriod(period Period) {
	d.Command.Transfer.Period = period
}

// SetOperation sets the transfer sub-operation (request/query/approve/reject/cancel).
func (d *DomainTransferTypeCommand) SetOperation(op TransferOp) {
	d.Command.Operation = op
}
