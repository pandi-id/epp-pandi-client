package frames

import (
	"encoding/xml"
	"fmt"
	"strconv"
)

// Fee extension namespaces.
//
// NameSpaceFee10 is the IETF standard (RFC 8748) used by ICANN gTLD registries.
// NameSpaceFee021 is the earlier draft (draft-ietf-regext-epp-fees-0.21) that
// some registries still run; its command/response shapes are the same except
// that <fee:currency> sits inside each <fee:cd> of a check response.
const (
	NameSpaceFee10  = "urn:ietf:params:xml:ns:epp:fee-1.0"
	NameSpaceFee021 = "urn:ietf:params:xml:ns:epp:fee-0.21"
)

// FeeNamespace is the namespace used when marshalling fee command extensions.
// Set it to NameSpaceFee021 for registries that only support the draft.
// It must also appear in the login <extURI> list (see epp.DefaultExtensionURIs).
var FeeNamespace = NameSpaceFee10

// ---- Shared elements ----

// FeeCommandName is the "name" attribute of <fee:command>.
// RFC 8748 Section 3.1: https://www.rfc-editor.org/rfc/rfc8748.html#section-3.1
type FeeCommandName string

const (
	FeeCommandCreate   FeeCommandName = "create"
	FeeCommandRenew    FeeCommandName = "renew"
	FeeCommandTransfer FeeCommandName = "transfer"
	FeeCommandRestore  FeeCommandName = "restore"
	FeeCommandUpdate   FeeCommandName = "update"
	FeeCommandDelete   FeeCommandName = "delete"
	FeeCommandCustom   FeeCommandName = "custom"
)

// FeeApplied is the "applied" attribute of <fee:fee>.
// RFC 8748 Section 3.4: https://www.rfc-editor.org/rfc/rfc8748.html#section-3.4
type FeeApplied string

const (
	FeeAppliedImmediate FeeApplied = "immediate"
	FeeAppliedDelayed   FeeApplied = "delayed"
)

// Fee represents <fee:fee>: a monetary amount with optional qualifiers.
// RFC 8748 Section 3.4: https://www.rfc-editor.org/rfc/rfc8748.html#section-3.4
//
// Amount is kept as the decimal string from the wire (e.g. "5000000.00") to
// avoid floating-point rounding; use Float for arithmetic.
type Fee struct {
	Amount      string     `xml:",chardata"`
	Description string     `xml:"description,attr,omitempty"`
	Refundable  *bool      `xml:"refundable,attr,omitempty"`
	GracePeriod string     `xml:"grace-period,attr,omitempty"` // xsd:duration, e.g. "P5D"
	Applied     FeeApplied `xml:"applied,attr,omitempty"`
}

// Float parses Amount as a float64.
func (f Fee) Float() (float64, error) { return strconv.ParseFloat(f.Amount, 64) }

// NewFee builds a Fee from a float with two decimals.
func NewFee(amount float64, description string) Fee {
	return Fee{Amount: strconv.FormatFloat(amount, 'f', 2, 64), Description: description}
}

// FeeCredit represents <fee:credit>, a negative amount returned to the client.
// RFC 8748 Section 3.5: https://www.rfc-editor.org/rfc/rfc8748.html#section-3.5
type FeeCredit struct {
	Amount      string `xml:",chardata"`
	Description string `xml:"description,attr,omitempty"`
}

// FeePeriod is <fee:period>, identical in shape to <domain:period>.
type FeePeriod = Period

// ---- Check command extension ----

// FeeCheckExtensionType is the <fee:check> extension of a domain <check>.
// RFC 8748 Section 5.1.1: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.1.1
//
// It asks the server to quote one or more commands for each name in the check.
type FeeCheckExtensionType struct {
	Currency string            `xml:"currency,omitempty"`
	Commands []FeeCheckCommand `xml:"command"`
}

// FeeCheckCommand is one <fee:command> inside <fee:check>.
type FeeCheckCommand struct {
	Name     FeeCommandName `xml:"name,attr"`
	Phase    string         `xml:"phase,attr,omitempty"`
	SubPhase string         `xml:"subphase,attr,omitempty"`
	Period   *FeePeriod     `xml:"period,omitempty"`
}

// MarshalXML writes <fee:check> in the namespace selected by FeeNamespace.
func (f FeeCheckExtensionType) MarshalXML(enc *xml.Encoder, _ xml.StartElement) error {
	type body FeeCheckExtensionType
	return enc.EncodeElement(body(f), xml.StartElement{Name: xml.Name{Space: FeeNamespace, Local: "check"}})
}

// Validate requires at least one command.
func (f FeeCheckExtensionType) Validate() error {
	if len(f.Commands) == 0 {
		return fmt.Errorf("fee check: at least one <fee:command> is required (RFC 8748 Section 5.1.1)")
	}
	return nil
}

// NewFeeCheck is a convenience constructor for the common single-command quote.
func NewFeeCheck(currency string, command FeeCommandName, period *Period) FeeCheckExtensionType {
	return FeeCheckExtensionType{
		Currency: currency,
		Commands: []FeeCheckCommand{{Name: command, Period: period}},
	}
}

// ---- Transform command extensions (create / renew / transfer / update) ----

// FeeTransform is the body shared by <fee:create>, <fee:renew>, <fee:transfer>
// and <fee:update>: the client acknowledges the fee it expects to pay.
// RFC 8748 Section 5.2: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.2
type FeeTransform struct {
	Currency string      `xml:"currency,omitempty"`
	Fees     []Fee       `xml:"fee"`
	Credits  []FeeCredit `xml:"credit,omitempty"`
}

// Validate requires at least one fee.
func (f FeeTransform) Validate() error {
	if len(f.Fees) == 0 {
		return fmt.Errorf("fee: at least one <fee:fee> is required (RFC 8748 Section 5.2)")
	}
	return nil
}

func marshalFeeTransform(enc *xml.Encoder, local string, f FeeTransform) error {
	return enc.EncodeElement(f, xml.StartElement{Name: xml.Name{Space: FeeNamespace, Local: local}})
}

// FeeCreateExtensionType is <fee:create>, attached to a domain <create>.
// RFC 8748 Section 5.2.1: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.2.1
type FeeCreateExtensionType struct{ FeeTransform }

func (f FeeCreateExtensionType) MarshalXML(enc *xml.Encoder, _ xml.StartElement) error {
	return marshalFeeTransform(enc, "create", f.FeeTransform)
}

// FeeRenewExtensionType is <fee:renew>, attached to a domain <renew>.
// RFC 8748 Section 5.2.3: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.2.3
type FeeRenewExtensionType struct{ FeeTransform }

func (f FeeRenewExtensionType) MarshalXML(enc *xml.Encoder, _ xml.StartElement) error {
	return marshalFeeTransform(enc, "renew", f.FeeTransform)
}

// FeeTransferExtensionType is <fee:transfer>, attached to a domain <transfer op="request">.
// RFC 8748 Section 5.2.4: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.2.4
type FeeTransferExtensionType struct{ FeeTransform }

func (f FeeTransferExtensionType) MarshalXML(enc *xml.Encoder, _ xml.StartElement) error {
	return marshalFeeTransform(enc, "transfer", f.FeeTransform)
}

// FeeUpdateExtensionType is <fee:update>, attached to a domain <update>
// (used for RGP restore fees alongside <rgp:update>).
// RFC 8748 Section 5.2.5: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.2.5
type FeeUpdateExtensionType struct{ FeeTransform }

func (f FeeUpdateExtensionType) MarshalXML(enc *xml.Encoder, _ xml.StartElement) error {
	return marshalFeeTransform(enc, "update", f.FeeTransform)
}

// NewFeeAck builds the common single-fee acknowledgement body.
func NewFeeAck(currency string, amount float64, description string) FeeTransform {
	return FeeTransform{Currency: currency, Fees: []Fee{NewFee(amount, description)}}
}

// ---- Responses ----
//
// Response types deliberately omit the namespace from their tags so the same
// structs decode fee-1.0 and fee-0.21 payloads. Set Response.Extension to a
// pointer of one of these before unmarshalling.

// FeeCheckDataType is <fee:chkData> in a domain check response.
// RFC 8748 Section 5.1.1: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.1.1
type FeeCheckDataType struct {
	CheckData FeeCheckData `xml:"chkData"`
}

// FeeCheckData holds the quoted fees for every object in the check.
type FeeCheckData struct {
	Currency string       `xml:"currency,omitempty"` // fee-1.0: once per chkData
	CD       []FeeCheckCD `xml:"cd"`
}

// FeeCheckCD is one <fee:cd>: the quotes for one object, or a reason why it
// could not be quoted.
type FeeCheckCD struct {
	Available *bool            `xml:"avail,attr,omitempty"`
	ObjectID  string           `xml:"objID"`
	Currency  string           `xml:"currency,omitempty"` // fee-0.21: per cd
	Class     string           `xml:"class,omitempty"`
	Commands  []FeeCommandData `xml:"command"`
	Reason    string           `xml:"reason,omitempty"`
}

// FeeCommandData is one quoted <fee:command> in a check response.
type FeeCommandData struct {
	Name     FeeCommandName `xml:"name,attr"`
	Phase    string         `xml:"phase,attr,omitempty"`
	SubPhase string         `xml:"subphase,attr,omitempty"`
	Standard *bool          `xml:"standard,attr,omitempty"`
	Period   *FeePeriod     `xml:"period,omitempty"`
	Fees     []Fee          `xml:"fee,omitempty"`
	Credits  []FeeCredit    `xml:"credit,omitempty"`
	Class    string         `xml:"class,omitempty"`
	Reason   string         `xml:"reason,omitempty"`
}

// Total sums the fees (and subtracts credits) of a quoted command.
func (c FeeCommandData) Total() (float64, error) {
	var total float64
	for _, f := range c.Fees {
		v, err := f.Float()
		if err != nil {
			return 0, err
		}
		total += v
	}
	for _, cr := range c.Credits {
		v, err := strconv.ParseFloat(cr.Amount, 64)
		if err != nil {
			return 0, err
		}
		total += v // credits are negative on the wire
	}
	return total, nil
}

// FeeTransformData is the body shared by <fee:creData>, <fee:renData>,
// <fee:trnData>, <fee:updData> and <fee:delData>.
// RFC 8748 Section 5.2: https://www.rfc-editor.org/rfc/rfc8748.html#section-5.2
type FeeTransformData struct {
	Currency    string      `xml:"currency"`
	Period      *FeePeriod  `xml:"period,omitempty"`
	Fees        []Fee       `xml:"fee,omitempty"`
	Credits     []FeeCredit `xml:"credit,omitempty"`
	Balance     string      `xml:"balance,omitempty"`
	CreditLimit string      `xml:"creditLimit,omitempty"`
}

// FeeCreateDataType is <fee:creData> in a domain create response.
type FeeCreateDataType struct {
	CreateData FeeTransformData `xml:"creData"`
}

// FeeRenewDataType is <fee:renData> in a domain renew response.
type FeeRenewDataType struct {
	RenewData FeeTransformData `xml:"renData"`
}

// FeeTransferDataType is <fee:trnData> in a domain transfer response.
type FeeTransferDataType struct {
	TransferData FeeTransformData `xml:"trnData"`
}

// FeeUpdateDataType is <fee:updData> in a domain update (restore) response.
type FeeUpdateDataType struct {
	UpdateData FeeTransformData `xml:"updData"`
}

// FeeDeleteDataType is <fee:delData> in a domain delete response (credits).
type FeeDeleteDataType struct {
	DeleteData FeeTransformData `xml:"delData"`
}
