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

// DomainInfoType implements the EPP <info> command for domain objects.
// RFC 5731 Section 3.1.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.1.2
//
// The optional Extension carries e.g. LaunchInfoExtensionType (RFC 8334 Section 3.2).
type DomainInfoType struct {
	Info      DomainInfo      `xml:"urn:ietf:params:xml:ns:domain-1.0 command>info>info"`
	Extension *ExtensionBlock `xml:"command>extension,omitempty"`
}

// SetExtension attaches an extension payload (e.g. LaunchInfoExtensionType) to the info command.
func (d *DomainInfoType) SetExtension(ext interface{}) {
	d.Extension = &ExtensionBlock{Value: ext}
}

// Validate requires a name and validates any extension.
func (d *DomainInfoType) Validate() error {
	if d.Info.Name.Name == "" {
		return fmt.Errorf("domain info: name is required")
	}
	return d.Extension.Validate()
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
// DomainRenewType implements the EPP <renew> command for domain objects.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
//
// The optional Extension carries e.g. FeeRenewExtensionType (RFC 8748 Section 5.2.3).
type DomainRenewType struct {
	Renew     DomainRenew     `xml:"urn:ietf:params:xml:ns:domain-1.0 command>renew>renew"`
	Extension *ExtensionBlock `xml:"command>extension,omitempty"`
}

// SetExtension attaches an extension payload (e.g. FeeRenewExtensionType) to the renew command.
func (d *DomainRenewType) SetExtension(ext interface{}) {
	d.Extension = &ExtensionBlock{Value: ext}
}

// DomainRenew represents a domain renew command.
//
// ExpireDate is an xs:date (YYYY-MM-DD) per RFC 5731 Section 3.2.3; it MUST
// equal the registry's current expiry date so that duplicate renewals are
// rejected. Period is optional (server default applies when omitted).
type DomainRenew struct {
	Name       string  `xml:"name"`
	ExpireDate Date    `xml:"curExpDate"`
	Period     *Period `xml:"period,omitempty"`
}

func (d *DomainRenewType) SetDomain(domain string) {
	d.Renew.Name = domain
}

// SetExpDate sets <curExpDate> from a time value; only the calendar date (UTC)
// is sent, as the element is an xs:date.
func (d *DomainRenewType) SetExpDate(exp time.Time) {
	d.Renew.ExpireDate = DateOf(exp)
}

// SetCurExpDate sets <curExpDate> from a "YYYY-MM-DD" string.
func (d *DomainRenewType) SetCurExpDate(date string) error {
	p, err := ParseDate(date)
	if err != nil {
		return err
	}
	d.Renew.ExpireDate = p
	return nil
}

// Validate requires name and curExpDate.
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
func (d *DomainRenewType) Validate() error {
	if d.Renew.Name == "" {
		return fmt.Errorf("domain renew: name is required")
	}
	if d.Renew.ExpireDate.IsZero() {
		return fmt.Errorf("domain renew: curExpDate is required (RFC 5731 Section 3.2.3)")
	}
	if d.Renew.Period != nil && (d.Renew.Period.Value < 1 || d.Renew.Period.Value > 99) {
		return fmt.Errorf("domain renew: period must be 1..99, got %d", d.Renew.Period.Value)
	}
	return d.Extension.Validate()
}
func (d *DomainRenewType) SetPeriod(period Period) {
	d.Renew.Period = &period
}

/**
Delete Domain
see https://datatracker.ietf.org/doc/html/rfc5731#section-3.2.2 for more detail
*/
// DomainDeleteType implements the EPP <delete> command for domain objects.
// RFC 5731 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.2
//
// The optional Extension carries e.g. LaunchDeleteExtensionType (RFC 8334 Section 3.4).
type DomainDeleteType struct {
	Delete    DomainDelete    `xml:"urn:ietf:params:xml:ns:domain-1.0 command>delete>delete"`
	Extension *ExtensionBlock `xml:"command>extension,omitempty"`
}

// SetExtension attaches an extension payload (e.g. LaunchDeleteExtensionType) to the delete command.
func (d *DomainDeleteType) SetExtension(ext interface{}) {
	d.Extension = &ExtensionBlock{Value: ext}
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
// DomainTransferTypeCommand implements the EPP <transfer> command for domain objects.
// RFC 5731 Section 3.2.4: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.4
//
// The optional Extension carries e.g. FeeTransferExtensionType (RFC 8748 Section 5.2.4).
type DomainTransferTypeCommand struct {
	Command   DomainTransferType `xml:"command>transfer"`
	Extension *ExtensionBlock    `xml:"command>extension,omitempty"`
}

// SetExtension attaches an extension payload (e.g. FeeTransferExtensionType) to the transfer command.
func (d *DomainTransferTypeCommand) SetExtension(ext interface{}) {
	d.Extension = &ExtensionBlock{Value: ext}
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
