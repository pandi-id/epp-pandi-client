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

// Validate returns an error if both dsData and keyData are populated (mutually exclusive per RFC 5910).
func (d DNSSECOrKeyData) Validate() error {
	if len(d.DNSSECData) > 0 && len(d.KeyData) > 0 {
		return fmt.Errorf("secDNS: dsData and keyData are mutually exclusive per RFC 5910 Section 2.2")
	}
	return nil
}

// DNSSECExtensionUpdate implements extension for update from secDNS-1.1
type DNSSECExtensionUpdate struct {
	Remove                 DNSSECRemove    `xml:"rem,omitempty"`
	Add                    DNSSECOrKeyData `xml:"add,omitempty"`
	ChangeMaxSignatureLife int             `xml:"chg>maxSigLife,omitempty"`
	Urgent                 bool            `xml:"urgent,attr"`
}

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
	DNSSECdata []DNSSEC         `xml:"dsData"`
	KeyData    []DNSSECKeyData  `xml:"keyData"`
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
