package frames

import "fmt"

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
	Update    DomainRestore   `xml:"urn:ietf:params:xml:ns:domain-1.0 command>update>update"`
	Extension *ExtensionBlock `xml:"command>extension"`
}

// NewDomainRestore builds a restore request (op="request") for name.
// RFC 3915 Section 3.1: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.1
func NewDomainRestore(name string) *DomainRestoreType {
	d := &DomainRestoreType{}
	d.SetDomain(name)
	return d
}

// AddExtension appends another extension (e.g. FeeUpdateExtensionType for a
// restore fee) next to the RGP restore request.
func (d *DomainRestoreType) AddExtension(ext interface{}) {
	rgp := RgpUpdateType{Rgp: RgpType{Restore: Restore{Op: RestoreOpRequest}}}
	if d.Extension == nil {
		d.Extension = &ExtensionBlock{Value: Extensions{rgp}}
	}
	switch v := d.Extension.Value.(type) {
	case Extensions:
		d.Extension.Value = append(v, ext)
	default:
		d.Extension.Value = Extensions{v, ext}
	}
}

// Validate ensures the RGP restore request is present.
func (d *DomainRestoreType) Validate() error {
	if d.Update.Name == "" {
		return fmt.Errorf("domain restore: name is required")
	}
	if d.Extension == nil || d.Extension.Value == nil {
		return fmt.Errorf("domain restore: rgp restore extension is required (RFC 3915 Section 3.1)")
	}
	return d.Extension.Validate()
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

// SetDomain sets the domain name to be restored and installs the
// <rgp:restore op="request"/> extension.
func (d *DomainRestoreType) SetDomain(domain string) {
	d.Update.Name = domain
	if d.Extension == nil {
		d.Extension = &ExtensionBlock{Value: RgpUpdateType{Rgp: RgpType{Restore: Restore{Op: RestoreOpRequest}}}}
	}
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

// SetReport installs the <rgp:restore op="report"> extension with the given report.
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
func (d *DomainRestoreReportType) SetReport(report RgpRestoreReport) {
	d.Extension = &RgpReportExtension{Rgp: RgpReportUpdateType{Restore: RgpRestoreElement{Op: RestoreOpReport, Report: &report}}}
}

// Validate ensures the report and its required fields are present.
func (d *DomainRestoreReportType) Validate() error {
	if d.Update.Name == "" {
		return fmt.Errorf("domain restore report: name is required")
	}
	if d.Extension == nil {
		return fmt.Errorf("domain restore report: rgp report extension is required (RFC 3915 Section 3.2)")
	}
	if d.Extension.Rgp.Restore.Op != RestoreOpReport || d.Extension.Rgp.Restore.Report == nil {
		return fmt.Errorf("domain restore report: <rgp:restore op=\"report\"> with a <rgp:report> is required (RFC 3915 Section 3.2)")
	}
	r := d.Extension.Rgp.Restore.Report
	if r.PreData == "" || r.PostData == "" || r.DeleteTime == "" || r.RestoreTime == "" || r.RestoreReason == "" {
		return fmt.Errorf("domain restore report: preData, postData, delTime, resTime and resReason are required (RFC 3915 Section 3.2)")
	}
	if len(r.Statements) < 1 || len(r.Statements) > 2 {
		return fmt.Errorf("domain restore report: one or two statements are required (rgp-1.0.xsd reportType)")
	}
	return nil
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
	Restore RgpRestoreElement `xml:"restore"`
}

// RgpRestoreElement is <rgp:restore op="report"> with its <rgp:report> child.
// rgp-1.0.xsd restoreType: attribute op, element report (optional).
type RgpRestoreElement struct {
	Op     RestoreOp         `xml:"op,attr"`
	Report *RgpRestoreReport `xml:"report,omitempty"`
}

// RgpRestoreReport is the <rgp:report> body.
// RFC 3915 Section 3.2: https://www.rfc-editor.org/rfc/rfc3915.html#section-3.2
//
// Required: PreData, PostData, DeleteTime, RestoreTime, RestoreReason and one
// or two Statements (rgp-1.0.xsd reportType, statement maxOccurs="2").
// Optional: Other.
type RgpRestoreReport struct {
	PreData       string   `xml:"preData"`
	PostData      string   `xml:"postData"`
	DeleteTime    string   `xml:"delTime"`
	RestoreTime   string   `xml:"resTime"`
	RestoreReason string   `xml:"resReason"`
	Statements    []string `xml:"statement"`
	Other         string   `xml:"other,omitempty"`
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
