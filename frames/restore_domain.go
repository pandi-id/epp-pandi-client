package frames

// NameSpaceRGP10 is the XML namespace for the EPP RGP (Registry Grace Period) extension.
// Defined in RFC 3915: urn:ietf:params:xml:ns:rgp-1.0
const (
	NameSpaceRGP10 = "urn:ietf:params:xml:ns:rgp-1.0"
)

// DomainRestoreType implements the EPP <update> command with an RGP restore request extension.
// RFC 3915 Section 3.1: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.1
//
// This is step 1 of the restore process: the registrar requests restoration of
// a domain that is in the redemptionPeriod grace period. The server returns
// pendingRestore status and waits for the restore report (step 2).
type DomainRestoreType struct {
	Update    DomainRestore  `xml:"urn:ietf:params:xml:ns:domain-1.0 command>update>update"`
	Extension *RgpUpdateType `xml:"command>extension"`
}

// DomainRestore represents the <domain:update> element body for a restore request.
// Child fields use plain tag names because DomainRestoreType.Update already
// encodes the full path via the namespace tag.
type DomainRestore struct {
	Name string `xml:"name"`
}

// RgpUpdateType wraps the RGP <update> extension element.
// RFC 3915 Section 3.1: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.1
type RgpUpdateType struct {
	Rgp RgpType `xml:"urn:ietf:params:xml:ns:rgp-1.0 update"`
}

// RgpType represents the <rgp:update> element with a restore child.
type RgpType struct {
	Restore Restore `xml:"restore"`
}

// RestoreOp represents valid RGP restore operation values.
// RFC 3915 Section 3: https://www.rfc-editor.org/rfc/rfc3915.html#section-3
type RestoreOp string

const (
	RestoreOpRequest RestoreOp = "request"
	RestoreOpReport  RestoreOp = "report"
)

// Restore represents the <rgp:restore> element with an op attribute.
// Op must be RestoreOpRequest for step 1 or RestoreOpReport for step 2.
type Restore struct {
	Op     RestoreOp         `xml:"op,attr"`
	Report *RgpRestoreReport `xml:"report,omitempty"`
}

// SetDomain sets the domain name to be restored.
func (d *DomainRestoreType) SetDomain(domain string) {
	d.Update.Name = domain
}

// ---- RGP Restore Report (Step 2) ----

// DomainRestoreReportType implements the EPP <update> command with an RGP restore report extension.
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
//
// This is step 2 of the restore process: the registrar submits a restore report
// within the five-day restore period. The report must include pre/post WHOIS
// snapshots and the reason for restoration.
type DomainRestoreReportType struct {
	Update    DomainRestoreReport `xml:"urn:ietf:params:xml:ns:domain-1.0 command>update>update"`
	Extension *RgpReportExtension `xml:"command>extension"`
}

// DomainRestoreReport represents the <domain:update> element body for a restore report.
type DomainRestoreReport struct {
	Name string `xml:"name"`
}

// RgpReportExtension wraps the RGP restore report extension.
type RgpReportExtension struct {
	Rgp RgpReportUpdateType `xml:"urn:ietf:params:xml:ns:rgp-1.0 update"`
}

// RgpReportUpdateType represents the <rgp:update> element containing a restore report.
type RgpReportUpdateType struct {
	Restore RgpRestoreReport `xml:"restore"`
}

// RgpRestoreReport represents the full restore report body.
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
//
// Required fields: PreData, PostData, DeleteTime, RestoreTime, RestoreReason, Statements.
// Optional: Other (free-form field for additional info).
type RgpRestoreReport struct {
	Op            RestoreOp `xml:"op,attr"`
	PreData       string    `xml:"preData"`
	PostData      string    `xml:"postData"`
	DeleteTime    string    `xml:"delTime"`
	RestoreTime   string    `xml:"resTime"`
	RestoreReason string    `xml:"resReason"`
	Statements    []string  `xml:"statement"`
	Other         string    `xml:"other,omitempty"`
}

// SetDomain sets the domain name for the restore report.
func (d *DomainRestoreReportType) SetDomain(domain string) {
	d.Update.Name = domain
}

// ---- RGP Info Response Extension ----

// RgpInfoDataType represents the RGP extension data in an EPP <info> response.
// RFC 3915 Section 4: https://www.rfc-editor.org/rfc/rfc3915.html#section-4
type RgpInfoDataType struct {
	InfoData RgpInfoData `xml:"urn:ietf:params:xml:ns:rgp-1.0 infData"`
}

// RgpInfoData contains one or more RGP status codes for a domain.
type RgpInfoData struct {
	RgpStatus []RgpStatus `xml:"rgpStatus"`
}

// RgpStatus represents a single RGP status with its s attribute.
// RFC 3915 Section 2: https://www.rfc-editor.org/rfc/rfc3915.html#section-2
type RgpStatus struct {
	Status string `xml:"s,attr"`
}
