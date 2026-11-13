package frames

import (
	"fmt"
	"time"
)

// Reference: https://datatracker.ietf.org/doc/html/rfc5731
// DomainCheckType implements extension for check from domain-1.0.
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

// Validate requires at least one name and validates any extension.
// RFC 5731 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.1
func (d *DomainCheckType) Validate() error {
	if len(d.Check.Names) == 0 {
		return fmt.Errorf("domain check: at least one name is required")
	}
	return d.Extension.Validate()
}

// DomainInfoType implements extension for info from domain-1.0.
type DomainInfoType struct {
	Info DomainInfo `xml:"urn:ietf:params:xml:ns:domain-1.0 command>info>info"`
}

// DomainInfo represents a domain info command.
type DomainInfo struct {
	Name     DomainInfoName `xml:"name"`
	AuthInfo *AuthInfo      `xml:"authInfo,omitempty"`
}

// DomainInfoName represents a domain name in a domain info response.
type DomainInfoName struct {
	Name  string          `xml:",chardata"`
	Hosts DomainHostsType `xml:"hosts,attr,omitempty"`
}

// DomainHostsType represents the string value of host types.
type DomainHostsType string

// Constants representing the string value of host value types.
const (
	DomainHostsAll  DomainHostsType = "all"
	DomainHostsDel  DomainHostsType = "del"
	DomainHostsNone DomainHostsType = "none"
	DomainHostsSub  DomainHostsType = "sub"
)

func (d *DomainInfoType) SetDomain(domain string) {
	d.Info.Name.Name = domain
}
func (d *DomainInfoType) SetAuthInfo(password string) {
	d.Info.AuthInfo = &AuthInfo{Password: password}
}

/**
Renew Domain
see https://datatracker.ietf.org/doc/html/rfc5731#section-3.2.3 for more detail
*/
// DomainRenewType implements extension for renew from domain-1.0.
type DomainRenewType struct {
	Renew DomainRenew `xml:"urn:ietf:params:xml:ns:domain-1.0 command>renew>renew"`
}

// DomainRenew represents a domain renew command.
type DomainRenew struct {
	Name       string    `xml:"name"`
	ExpireDate time.Time `xml:"curExpDate"`
	Period     *Period   `xml:"period,omitempty"`
}

func (d *DomainRenewType) SetDomain(domain string) {
	d.Renew.Name = domain
}
func (d *DomainRenewType) SetExpDate(exp time.Time) {
	d.Renew.ExpireDate = exp
}
func (d *DomainRenewType) SetPeriod(period Period) {
	d.Renew.Period = &period
}

/**
Delete Domain
see https://datatracker.ietf.org/doc/html/rfc5731#section-3.2.2 for more detail
*/
// DomainDeleteType implements extension for delete from domain-1.0.
type DomainDeleteType struct {
	Delete DomainDelete `xml:"urn:ietf:params:xml:ns:domain-1.0 command>delete>delete"`
}

// DomainDelete represents a domain delete command.
type DomainDelete struct {
	Name string `xml:"name"`
}

func (d *DomainDeleteType) SetDomain(domain string) {
	d.Delete.Name = domain
}

// TransferOp represents valid EPP transfer operation values.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
type TransferOp string

const (
	TransferOpRequest TransferOp = "request"
	TransferOpQuery   TransferOp = "query"
	TransferOpApprove TransferOp = "approve"
	TransferOpReject  TransferOp = "reject"
	TransferOpCancel  TransferOp = "cancel"
)

/**
TRANSFER DOMAIN
*/
// DomainTransferTypeCommand implements extension for transfer from domain-1.0.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
type DomainTransferTypeCommand struct {
	Command DomainTransferType `xml:"command>transfer"`
}

// DomainTransferType wraps the domain transfer element with its op attribute.
type DomainTransferType struct {
	Transfer  DomainTransfer `xml:"urn:ietf:params:xml:ns:domain-1.0 transfer"`
	Operation TransferOp     `xml:"op,attr"`
}

// DomainTransfer represents a domain transfer command.
type DomainTransfer struct {
	Name     string    `xml:"name"`
	Period   *Period   `xml:"period,omitempty"`
	AuthInfo *AuthInfo `xml:"authInfo,omitempty"`
}

func (d *DomainTransferTypeCommand) SetDomain(domain string) {
	d.Command.Transfer.Name = domain
}
func (d *DomainTransferTypeCommand) SetAuthInfo(password string) {
	d.Command.Transfer.AuthInfo = &AuthInfo{Password: password}
}
func (d *DomainTransferTypeCommand) SetPeriod(period Period) {
	d.Command.Transfer.Period = &period
}
func (d *DomainTransferTypeCommand) SetOperation(op TransferOp) {
	d.Command.Operation = op
}
