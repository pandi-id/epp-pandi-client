package frames

import "fmt"

// DomainUpdateType implements the EPP <update> command for domain objects.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
//
// The Extension field carries an optional DNSSEC or RGP extension inside
// <command><extension>...</extension></command>, as a sibling of <update>.
// Use DNSSECExtensionUpdateType or RgpUpdateType as the value.

// DomainStatusType represents available status values.
// RFC 5731 Section 2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-2.3
type DomainStatusType string

// Constants representing the string value of status value types.
const (
	DomainStatusClientDeleteProhibited   DomainStatusType = "clientDeleteProhibited"
	DomainStatusClientHold               DomainStatusType = "clientHold"
	DomainStatusClientRenewProhibited    DomainStatusType = "clientRenewProhibited"
	DomainStatusClientTransferProhibited DomainStatusType = "clientTransferProhibited"
	DomainStatusClientUpdateProhibited   DomainStatusType = "clientUpdateProhibited"
	DomainStatusInactive                 DomainStatusType = "inactive"
	DomainStatusOk                       DomainStatusType = "ok"
	DomainStatusPendingCreate            DomainStatusType = "pendingCreate"
	DomainStatusPendingDelete            DomainStatusType = "pendingDelete"
	DomainStatusPendingRenew             DomainStatusType = "pendingRenew"
	DomainStatusPendingTransfer          DomainStatusType = "pendingTransfer"
	DomainStatusPendingUpdate            DomainStatusType = "pendingUpdate"
	DomainStatusServerDeleteProhibited   DomainStatusType = "serverDeleteProhibited"
	DomainStatusServerHold               DomainStatusType = "serverHold"
	DomainStatusServerRenewProhibited    DomainStatusType = "serverRenewProhibited"
	DomainStatusServerTransferProhibited DomainStatusType = "serverTransferProhibited"
	DomainStatusServerUpdateProhibited   DomainStatusType = "serverUpdateProhibited"
)

// DomainUpdateType implements extension for update from domain-1.0.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
//
// The Update field is placed inside <command><update><domain:update> and the
// Extension field is a sibling <command><extension> element (not nested inside update).
type DomainUpdateType struct {
	Update    DomainUpdate    `xml:"urn:ietf:params:xml:ns:domain-1.0 command>update>update"`
	Extension *ExtensionBlock `xml:"command>extension,omitempty"`
}

// DomainUpdate represents the <domain:update> element body.
// Child fields use plain tag names because the parent DomainUpdateType.Update
// field already encodes the full path command>update>update via the namespace tag.
type DomainUpdate struct {
	Name   string           `xml:"name"`
	Add    *DomainAddRemove `xml:"add,omitempty"`
	Remove *DomainAddRemove `xml:"rem,omitempty"`
	Change *DomainChange    `xml:"chg,omitempty"`
}

// DomainAddRemove represents the <add> or <rem> block inside a domain update.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
//
// NameServer is a pointer so an unset value is omitted; an empty <domain:ns/>
// is rejected by the domain-1.0 schema.
type DomainAddRemove struct {
	NameServer *NameServer    `xml:"ns,omitempty"`
	Contact    []Contact      `xml:"contact,omitempty"`
	Status     []DomainStatus `xml:"status,omitempty"`
}

// DomainChange represents the <chg> block inside a domain update.
type DomainChange struct {
	Registrant string    `xml:"registrant,omitempty"`
	AuthInfo   *AuthInfo `xml:"authInfo,omitempty"`
}

// DomainStatus represents a status element with a type attribute and optional text.
type DomainStatus struct {
	Status           string           `xml:",chardata"`
	DomainStatusType DomainStatusType `xml:"s,attr"`
	Language         string           `xml:"lang,attr,omitempty"`
}

// SetDomain sets the domain name to be updated.
func (d *DomainUpdateType) SetDomain(domain string) {
	d.Update.Name = domain
}

// Validate checks that the update carries at least one change block or an
// extension, and validates the extension.
// RFC 5731 Section 3.2.5: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.5
func (d *DomainUpdateType) Validate() error {
	if d.Update.Name == "" {
		return fmt.Errorf("domain update: name is required")
	}
	if d.Update.Add == nil && d.Update.Remove == nil && d.Update.Change == nil && d.Extension == nil {
		return fmt.Errorf("domain update: at least one of add, rem, chg or an extension is required")
	}
	for _, blk := range []*DomainAddRemove{d.Update.Add, d.Update.Remove} {
		if blk != nil {
			if err := blk.NameServer.Validate(); err != nil {
				return fmt.Errorf("domain update: %w", err)
			}
		}
	}
	return d.Extension.Validate()
}

// ChangeData sets the <chg> block with new registrant or authInfo.
func (d *DomainUpdateType) ChangeData(data DomainChange) {
	domainChange := &data
	d.Update.Change = domainChange
}

// RemoveData sets the <rem> block for removing nameservers, contacts, or statuses.
func (d *DomainUpdateType) RemoveData(data DomainAddRemove) {
	domainAddRemove := &data
	d.Update.Remove = domainAddRemove
}

// AddData sets the <add> block for adding nameservers, contacts, or statuses.
func (d *DomainUpdateType) AddData(data DomainAddRemove) {
	domainAddRemove := &data
	d.Update.Add = domainAddRemove
}

// SetExtension attaches an extension payload (DNSSEC, RGP, etc.) to the update command.
// The value must be a struct with proper XML namespace tags.
func (d *DomainUpdateType) SetExtension(ext interface{}) {
	d.Extension = &ExtensionBlock{Value: ext}
}

// ChangeDnssec attaches a DNSSEC update extension to the domain update command.
// RFC 5910 Section 5.3: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.3
func (d *DomainUpdateType) ChangeDnssec(data DNSSECExtensionUpdateType) {
	d.SetExtension(data)
}
