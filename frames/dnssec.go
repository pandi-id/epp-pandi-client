package frames

import "fmt"

// Name space constant for the extension.
const (
	NameSpaceDNSSEC10 = "urn:ietf:params:xml:ns:secDNS-1.0"
	NameSpaceDNSSEC11 = "urn:ietf:params:xml:ns:secDNS-1.1"
)

// DNSSECExtensionCreateType implements extension for create from secDNS-1.1
type DNSSECExtensionCreateType struct {
	Create DNSSECOrKeyData `xml:"urn:ietf:params:xml:ns:secDNS-1.1 create"`
}

// DNSSECExtensionUpdateType implements extension for Update from secDNS-1.1
type DNSSECExtensionUpdateType struct {
	Update DNSSECExtensionUpdate `xml:"urn:ietf:params:xml:ns:secDNS-1.1 update"`
}

// DNSSECExtensionInfoDataType represents extension for info data from secDNS-1.1
type DNSSECExtensionInfoDataType struct {
	InfoData DNSSECOrKeyData `xml:"urn:ietf:params:xml:ns:secDNS-1.1 infData"`
}

// DNSSECOrKeyData represents DNSSEC data or key data.
// RFC 5910 Section 2.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-2.2
//
// Either DNSSECData (dsData) or KeyData (keyData) must be populated, but not both.
// Use NewDNSSECDataSet or NewKeyDataSet to construct a valid value.
type DNSSECOrKeyData struct {
	MaxSignatureLife int             `xml:"maxSigLife,omitempty"`
	DNSSECData       []DNSSEC        `xml:"dsData,omitempty"`
	KeyData          []DNSSECKeyData `xml:"keyData,omitempty"`
}

// NewDNSSECDataSet constructs a DNSSECOrKeyData using DS records.
// RFC 5910 Section 2.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-2.2
func NewDNSSECDataSet(records ...DNSSEC) DNSSECOrKeyData {
	return DNSSECOrKeyData{DNSSECData: records}
}

// NewKeyDataSet constructs a DNSSECOrKeyData using key records.
// RFC 5910 Section 2.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-2.2
func NewKeyDataSet(keys ...DNSSECKeyData) DNSSECOrKeyData {
	return DNSSECOrKeyData{KeyData: keys}
}

// Validate returns an error if both dsData and keyData are populated, or neither is.
// RFC 5910 Section 2.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-2.2
func (d DNSSECOrKeyData) Validate() error {
	if len(d.DNSSECData) > 0 && len(d.KeyData) > 0 {
		return fmt.Errorf("secDNS: dsData and keyData are mutually exclusive per RFC 5910 Section 2.2")
	}
	if len(d.DNSSECData) == 0 && len(d.KeyData) == 0 {
		return fmt.Errorf("secDNS: at least one dsData or keyData is required per RFC 5910 Section 2.2")
	}
	return nil
}

// DNSSECExtensionUpdate implements extension for update from secDNS-1.1.
// RFC 5910 Section 5.3: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.3
//
// All three blocks are pointers so that only the blocks actually set are
// emitted; the secDNS-1.1 schema rejects empty <rem/>, <add/> and <chg/>.
type DNSSECExtensionUpdate struct {
	Remove *DNSSECRemove    `xml:"rem,omitempty"`
	Add    *DNSSECOrKeyData `xml:"add,omitempty"`
	Change *DNSSECChange    `xml:"chg,omitempty"`
	Urgent bool             `xml:"urgent,attr,omitempty"`
}

// DNSSECChange represents the <secDNS:chg> block of a DNSSEC update.
// RFC 5910 Section 5.3: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.3
type DNSSECChange struct {
	MaxSignatureLife int `xml:"maxSigLife"`
}

// Validate checks the update against RFC 5910 Section 5.3: at least one of
// rem/add/chg must be present, and a rem block must be internally consistent.
func (u DNSSECExtensionUpdate) Validate() error {
	if u.Remove == nil && u.Add == nil && u.Change == nil {
		return fmt.Errorf("secDNS: update must contain at least one of rem, add or chg (RFC 5910 Section 5.3)")
	}
	if u.Remove != nil {
		if err := u.Remove.Validate(); err != nil {
			return err
		}
	}
	if u.Add != nil {
		if err := u.Add.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// Validate delegates to the wrapped update block.
func (u DNSSECExtensionUpdateType) Validate() error { return u.Update.Validate() }

// RemoveAll requests removal of every DS/key record (<secDNS:rem><secDNS:all>true</secDNS:all></secDNS:rem>).
// RFC 5910 Section 5.3: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.3
func (u *DNSSECExtensionUpdateType) RemoveAll() *DNSSECExtensionUpdateType {
	u.Update.Remove = &DNSSECRemove{All: &DNSSECRemoveAll{Value: true}}
	return u
}

// RemoveDS requests removal of specific DS records.
func (u *DNSSECExtensionUpdateType) RemoveDS(records ...DNSSEC) *DNSSECExtensionUpdateType {
	if u.Update.Remove == nil {
		u.Update.Remove = &DNSSECRemove{}
	}
	u.Update.Remove.DNSSECdata = append(u.Update.Remove.DNSSECdata, records...)
	return u
}

// AddDS adds DS records.
func (u *DNSSECExtensionUpdateType) AddDS(records ...DNSSEC) *DNSSECExtensionUpdateType {
	if u.Update.Add == nil {
		u.Update.Add = &DNSSECOrKeyData{}
	}
	u.Update.Add.DNSSECData = append(u.Update.Add.DNSSECData, records...)
	return u
}

// AddKeyData adds DNSKEY records (for registries that accept keyData instead of dsData).
func (u *DNSSECExtensionUpdateType) AddKeyData(keys ...DNSSECKeyData) *DNSSECExtensionUpdateType {
	if u.Update.Add == nil {
		u.Update.Add = &DNSSECOrKeyData{}
	}
	u.Update.Add.KeyData = append(u.Update.Add.KeyData, keys...)
	return u
}

// SetMaxSigLife sets <secDNS:chg><secDNS:maxSigLife>.
func (u *DNSSECExtensionUpdateType) SetMaxSigLife(seconds int) *DNSSECExtensionUpdateType {
	u.Update.Change = &DNSSECChange{MaxSignatureLife: seconds}
	return u
}

// Validate delegates to the wrapped create block.
func (c DNSSECExtensionCreateType) Validate() error { return c.Create.Validate() }

// DNSSECRemoveAll is a sentinel type that marshals to <secDNS:all>true</secDNS:all>.
// RFC 5910 Section 4.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-4.2
//
// Use this as DNSSECRemove.All when you want to remove all DNSSEC data.
type DNSSECRemoveAll struct {
	Value bool `xml:",chardata"`
}

// DNSSECRemove represents remove block for DNSSEC extension.
// RFC 5910 Section 4.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-4.2
//
// Set All to &DNSSECRemoveAll{Value: true} to remove all DNSSEC records,
// or populate DNSSECdata/KeyData to remove specific records.
type DNSSECRemove struct {
	All        *DNSSECRemoveAll `xml:"all,omitempty"`
	DNSSECdata []DNSSEC         `xml:"dsData,omitempty"`
	KeyData    []DNSSECKeyData  `xml:"keyData,omitempty"`
}

// Validate enforces the secDNS-1.1 remType choice: either <all>, or one or
// more dsData/keyData, never both and never nothing.
// RFC 5910 Section 5.3: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.3
func (r DNSSECRemove) Validate() error {
	hasData := len(r.DNSSECdata) > 0 || len(r.KeyData) > 0
	switch {
	case r.All != nil && hasData:
		return fmt.Errorf("secDNS: rem <all> and dsData/keyData are mutually exclusive (RFC 5910 Section 5.3)")
	case r.All == nil && !hasData:
		return fmt.Errorf("secDNS: rem must contain <all> or at least one dsData/keyData (RFC 5910 Section 5.3)")
	case len(r.DNSSECdata) > 0 && len(r.KeyData) > 0:
		return fmt.Errorf("secDNS: rem dsData and keyData are mutually exclusive (RFC 5910 Section 5.3)")
	}
	return nil
}

// DNSSEC represents DNSSEC data.
type DNSSEC struct {
	KeyTag     uint           `xml:"keyTag"`
	Algorithm  uint           `xml:"alg"`
	DigestType uint           `xml:"digestType"`
	Digest     string         `xml:"digest"`
	KeyData    *DNSSECKeyData `xml:"keyData,omitempty"`
}

// DNSSECKeyData represents key data for DNSSEC.
type DNSSECKeyData struct {
	Flags     uint   `xml:"flags"`
	Protocol  uint   `xml:"protocol"`
	Algorithm uint   `xml:"alg"`
	PublicKey string `xml:"pubKey"`
}
