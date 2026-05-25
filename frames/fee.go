package frames

// NameSpaceFee021 is the XML namespace for the EPP Fee extension v0.21.
// draft-ietf-regext-epp-fees: urn:ietf:params:xml:ns:epp:fee-0.21
const NameSpaceFee021 = "urn:ietf:params:xml:ns:epp:fee-0.21"

// ---- Shared types ----

// FeeAmount represents a <fee:fee> element with its attributes.
// draft-ietf-regext-epp-fees Section 3
type FeeAmount struct {
	Value       string `xml:",chardata"`
	Description string `xml:"description,attr,omitempty"`
	Refundable  string `xml:"refundable,attr,omitempty"`
	GracePeriod string `xml:"grace-period,attr,omitempty"`
}

// FeeTxnAck carries the currency and fee acknowledgement used in create/renew/transfer/update commands.
// draft-ietf-regext-epp-fees Section 3
type FeeTxnAck struct {
	Currency string      `xml:"currency"`
	Fees     []FeeAmount `xml:"fee,omitempty"`
}

// FeeTxnResponse carries the server-confirmed fee data returned in create/renew/transfer/update responses.
// draft-ietf-regext-epp-fees Section 3
type FeeTxnResponse struct {
	Currency    string      `xml:"currency"`
	Fees        []FeeAmount `xml:"fee,omitempty"`
	Balance     string      `xml:"balance,omitempty"`
	CreditLimit string      `xml:"creditLimit,omitempty"`
}

// ---- Command extensions ----

// FeeCheckExtensionType carries fee pricing queries in a domain <check> command.
// draft-ietf-regext-epp-fees Section 3.1
//
// Attach to DomainCheckType.Extension to request per-domain fee information
// for a specific command (create/renew/transfer/restore) and currency.
type FeeCheckExtensionType struct {
	Check FeeCheckQuery `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 check"`
}

// FeeCheckQuery is the body of the <fee:check> element.
type FeeCheckQuery struct {
	Currency string            `xml:"currency,omitempty"`
	Commands []FeeCommandQuery `xml:"command,omitempty"`
}

// FeeCommandQuery specifies the command type and period for a fee query.
type FeeCommandQuery struct {
	Name   string  `xml:"name,attr"`
	Phase  string  `xml:"phase,attr,omitempty"`
	Period *Period `xml:"period,omitempty"`
}

// FeeCreateExtensionType carries fee acknowledgement in a domain <create> command.
// draft-ietf-regext-epp-fees Section 3.1
//
// Must be included when creating premium domains; the server rejects the
// command if the acknowledged fee does not match the actual fee.
type FeeCreateExtensionType struct {
	Create FeeTxnAck `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 create"`
}

// FeeRenewExtensionType carries fee acknowledgement in a domain <renew> command.
// draft-ietf-regext-epp-fees Section 3.1
type FeeRenewExtensionType struct {
	Renew FeeTxnAck `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 renew"`
}

// FeeTransferExtensionType carries fee acknowledgement in a domain <transfer> command.
// draft-ietf-regext-epp-fees Section 3.1
type FeeTransferExtensionType struct {
	Transfer FeeTxnAck `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 transfer"`
}

// FeeUpdateExtensionType carries fee acknowledgement in a domain <update> command.
// draft-ietf-regext-epp-fees Section 3.1
//
// Used when an update carries a fee (e.g. RGP restore combined with a fee extension).
type FeeUpdateExtensionType struct {
	Update FeeTxnAck `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 update"`
}

// ---- Response types ----

// FeeCheckDataType represents <fee:chkData> in a domain check response.
// draft-ietf-regext-epp-fees Section 3.2
type FeeCheckDataType struct {
	CheckData FeeCheckData `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 chkData"`
}

// FeeCheckData contains one <fee:cd> entry per queried domain.
type FeeCheckData struct {
	Items []FeeCheckCD `xml:"cd"`
}

// FeeCheckCD holds the fee information for a single domain in a check response.
type FeeCheckCD struct {
	ObjID    string               `xml:"objID"`
	Currency string               `xml:"currency,omitempty"`
	Commands []FeeCommandResponse `xml:"command,omitempty"`
	Reason   string               `xml:"reason,omitempty"`
}

// FeeCommandResponse holds fee details for one command type in a check response.
type FeeCommandResponse struct {
	Name   string      `xml:"name,attr"`
	Phase  string      `xml:"phase,attr,omitempty"`
	Period *Period     `xml:"period,omitempty"`
	Fees   []FeeAmount `xml:"fee,omitempty"`
	Class  string      `xml:"class,omitempty"`
}

// FeeCreateDataType represents <fee:creData> in a domain create response.
// draft-ietf-regext-epp-fees Section 3.2
type FeeCreateDataType struct {
	CreateData FeeTxnResponse `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 creData"`
}

// FeeRenewDataType represents <fee:renData> in a domain renew response.
// draft-ietf-regext-epp-fees Section 3.2
type FeeRenewDataType struct {
	RenewData FeeTxnResponse `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 renData"`
}

// FeeTransferDataType represents <fee:trnData> in a domain transfer response.
// draft-ietf-regext-epp-fees Section 3.2
type FeeTransferDataType struct {
	TransferData FeeTxnResponse `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 trnData"`
}

// FeeUpdateDataType represents <fee:updData> in a domain update response (e.g. RGP restore).
// draft-ietf-regext-epp-fees Section 3.2
type FeeUpdateDataType struct {
	UpdateData FeeTxnResponse `xml:"urn:ietf:params:xml:ns:epp:fee-0.21 updData"`
}
