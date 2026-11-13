package frames

import "fmt"

// NameSpaceLaunch10 is the XML namespace for the EPP Launch Phase Mapping extension.
// Defined in RFC 8334: urn:ietf:params:xml:ns:launch-1.0
const (
	NameSpaceLaunch10 = "urn:ietf:params:xml:ns:launch-1.0"
)

// ---- Launch Check (Claims Check Phase) ----

// LaunchCheckExtensionType carries the launch phase in a domain <check> command.
// RFC 8334 Section 3.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.1
//
// Used to check claim availability of domain names during the claims phase.
type LaunchCheckExtensionType struct {
	Check LaunchCheck `xml:"urn:ietf:params:xml:ns:launch-1.0 check"`
}

// LaunchCheck represents the <launch:check> element.
type LaunchCheck struct {
	Type  string `xml:"type,attr,omitempty"`
	Phase string `xml:"phase"`
}

// ---- Launch Create — Sunrise Phase ----

// LaunchExtensionCreateSunriseType carries mark validation data for domain
// creation during sunrise.
// RFC 8334 Section 3.3.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3.1
//
// Exactly one validation model is used: <launch:codeMark> (code and/or mark,
// for registries with their own validator) or <smd:encodedSignedMark>
// (the base64 SMD file from the ICANN TMCH, RFC 7848 Section 2.4).
type LaunchExtensionCreateSunriseType struct {
	Create LaunchCreateSunrise `xml:"urn:ietf:params:xml:ns:launch-1.0 create"`
}

// LaunchCreateSunrise represents the <launch:create> element for the sunrise phase.
type LaunchCreateSunrise struct {
	Type              string             `xml:"type,attr,omitempty"` // "application" | "registration"
	Phase             LaunchPhase        `xml:"phase"`
	CodeMarks         []LaunchCodeMark   `xml:"codeMark,omitempty"`
	EncodedSignedMark *EncodedSignedMark `xml:"urn:ietf:params:xml:ns:signedMark-1.0 encodedSignedMark,omitempty"`
}

// LaunchCodeMark is <launch:codeMark>: a validator code and/or a Mark.
// RFC 8334 Section 2.6.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-2.6.1
type LaunchCodeMark struct {
	Code *LaunchCode `xml:"code,omitempty"`
	Mark *Mark       `xml:"urn:ietf:params:xml:ns:mark-1.0 mark,omitempty"`
}

// LaunchCode is <launch:code> with its optional validatorID attribute.
type LaunchCode struct {
	ValidatorID string `xml:"validatorID,attr,omitempty"`
	Value       string `xml:",chardata"`
}

// NewSunriseCreate builds a sunrise create extension from a base64 SMD payload
// (use ParseSMD to obtain it from a TMCH .smd file).
func NewSunriseCreate(encodedSMD string) LaunchExtensionCreateSunriseType {
	return LaunchExtensionCreateSunriseType{Create: LaunchCreateSunrise{
		Phase:             LaunchPhase{Name: "sunrise"},
		EncodedSignedMark: NewEncodedSignedMark(encodedSMD),
	}}
}

// Validate enforces RFC 8334 Section 3.3.1: a phase, and exactly one of
// codeMark or encodedSignedMark.
func (l LaunchExtensionCreateSunriseType) Validate() error {
	c := l.Create
	if c.Phase.Name == "" {
		return fmt.Errorf("launch create: phase is required")
	}
	hasCode, hasSMD := len(c.CodeMarks) > 0, c.EncodedSignedMark != nil && c.EncodedSignedMark.Value != ""
	switch {
	case hasCode && hasSMD:
		return fmt.Errorf("launch create: codeMark and encodedSignedMark are mutually exclusive (RFC 8334 Section 3.3.1)")
	case !hasCode && !hasSMD:
		return fmt.Errorf("launch create: sunrise requires codeMark or encodedSignedMark (RFC 8334 Section 3.3.1)")
	}
	return nil
}

// ---- Launch Create — Claims Phase ----

// LaunchExtensionCreateClaimsType carries claims notice acceptance for domain creation.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// During the claims phase the registrar must include a notice that the registrant
// has been presented with and accepted the TMCH claims notice.
type LaunchExtensionCreateClaimsType struct {
	Create LaunchCreateClaims `xml:"urn:ietf:params:xml:ns:launch-1.0 create"`
}

// LaunchCreateClaims represents the <launch:create> element for the claims phase.
type LaunchCreateClaims struct {
	Type    string         `xml:"type,attr,omitempty"`
	Phase   LaunchPhase    `xml:"phase"`
	Notices []LaunchNotice `xml:"notice"`
}

// Validate requires a phase and at least one notice.
// RFC 8334 Section 3.3.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3.2
func (l LaunchExtensionCreateClaimsType) Validate() error {
	if l.Create.Phase.Name == "" {
		return fmt.Errorf("launch create: phase is required")
	}
	if len(l.Create.Notices) == 0 {
		return fmt.Errorf("launch create: claims phase requires at least one notice (RFC 8334 Section 3.3.2)")
	}
	for _, n := range l.Create.Notices {
		if n.NoticeID.Value == "" || n.NotAfter == "" || n.AcceptedDate == "" {
			return fmt.Errorf("launch create: notice requires noticeID, notAfter and acceptedDate")
		}
	}
	return nil
}

// LaunchPhase represents the <launch:phase> element with a name attribute and optional sub-type.
// RFC 8334 Section 2.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-2.2
type LaunchPhase struct {
	Name    string `xml:",chardata"`
	SubType string `xml:"name,attr,omitempty"`
}

// LaunchNotice represents a TMCH claims notice for the claims phase create.
// RFC 8334 Section 3.3.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3.2
//
// NoticeID comes from the TMCH claims service lookup result (validatorID
// identifies a non-TMCH validator when the registry uses one).
// NotAfter is the RFC 3339 timestamp after which the notice expires.
// AcceptedDate is the RFC 3339 timestamp when the registrant accepted the notice.
type LaunchNotice struct {
	NoticeID     LaunchNoticeID `xml:"noticeID"`
	NotAfter     string         `xml:"notAfter"`
	AcceptedDate string         `xml:"acceptedDate"`
}

// LaunchNoticeID is <launch:noticeID> with its optional validatorID attribute.
type LaunchNoticeID struct {
	ValidatorID string `xml:"validatorID,attr,omitempty"`
	Value       string `xml:",chardata"`
}

// String returns the notice ID value.
func (n LaunchNoticeID) String() string { return n.Value }

// NewLaunchNotice builds a TMCH claims notice acknowledgement.
func NewLaunchNotice(noticeID, notAfter, acceptedDate string) LaunchNotice {
	return LaunchNotice{NoticeID: LaunchNoticeID{Value: noticeID}, NotAfter: notAfter, AcceptedDate: acceptedDate}
}

// ---- Launch Delete / Update (RFC 8334 Sections 3.4, 3.5) ----

// LaunchApplication identifies a launch application by phase and ID.
type LaunchApplication struct {
	Phase         LaunchPhase `xml:"phase"`
	ApplicationID string      `xml:"applicationID"`
}

// LaunchDeleteExtensionType withdraws a launch application via domain <delete>.
// RFC 8334 Section 3.4: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.4
type LaunchDeleteExtensionType struct {
	Delete LaunchApplication `xml:"urn:ietf:params:xml:ns:launch-1.0 delete"`
}

// LaunchUpdateExtensionType targets a launch application in a domain <update>.
// RFC 8334 Section 3.5: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.5
type LaunchUpdateExtensionType struct {
	Update LaunchApplication `xml:"urn:ietf:params:xml:ns:launch-1.0 update"`
}

func (a LaunchApplication) validate(what string) error {
	if a.Phase.Name == "" || a.ApplicationID == "" {
		return fmt.Errorf("launch %s: phase and applicationID are required (RFC 8334)", what)
	}
	return nil
}

// Validate requires phase and applicationID.
func (l LaunchDeleteExtensionType) Validate() error { return l.Delete.validate("delete") }

// Validate requires phase and applicationID.
func (l LaunchUpdateExtensionType) Validate() error { return l.Update.validate("update") }

// ---- Launch Info ----

// LaunchInfoExtensionType carries the launch phase (and optional application
// ID) in a domain <info> command, to query a pending sunrise application.
// RFC 8334 Section 3.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.2
type LaunchInfoExtensionType struct {
	Info LaunchInfo `xml:"urn:ietf:params:xml:ns:launch-1.0 info"`
}

// LaunchInfo represents the <launch:info> element.
type LaunchInfo struct {
	IncludeMark   *bool       `xml:"includeMark,attr,omitempty"`
	Phase         LaunchPhase `xml:"phase"`
	ApplicationID string      `xml:"applicationID,omitempty"`
}

// ---- Launch Check Response ----

// LaunchCheckDataType represents the launch extension data in a <check> response.
// RFC 8334 Section 5.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-5.1
type LaunchCheckDataType struct {
	CheckData LaunchCheckData `xml:"urn:ietf:params:xml:ns:launch-1.0 chkData"`
}

// LaunchCheckData contains the check results for one or more domain names.
type LaunchCheckData struct {
	Phase LaunchPhase `xml:"phase"`
	CD    []LaunchCD  `xml:"cd"`
}

// LaunchCD represents a single domain's claim check result.
type LaunchCD struct {
	Name      LaunchCDName     `xml:"name"`
	ClaimKeys []LaunchClaimKey `xml:"claimKey,omitempty"`
}

// ClaimKey returns the first claim key value, or "".
func (c LaunchCD) ClaimKey() string {
	if len(c.ClaimKeys) == 0 {
		return ""
	}
	return c.ClaimKeys[0].Value
}

// LaunchClaimKey is <launch:claimKey> with its optional validatorID attribute.
// RFC 8334 Section 3.1.1: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.1.1
type LaunchClaimKey struct {
	ValidatorID string `xml:"validatorID,attr,omitempty"`
	Value       string `xml:",chardata"`
}

// LaunchCDName holds the domain name and whether a claim exists.
// The Exists attribute is true if a TMCH claim exists for the name.
type LaunchCDName struct {
	Value  string `xml:",chardata"`
	Exists bool   `xml:"exists,attr"`
}

// ---- Launch Create Response ----

// LaunchCreateDataType represents the launch extension data in a <create> response.
// RFC 8334 Section 5.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-5.2
type LaunchCreateDataType struct {
	CreateData LaunchCreateData `xml:"urn:ietf:params:xml:ns:launch-1.0 creData"`
}

// LaunchCreateData contains the application ID and phase assigned by the registry.
type LaunchCreateData struct {
	Phase         LaunchPhase `xml:"phase"`
	ApplicationID string      `xml:"applicationID"`
}

// ---- Launch Info Response ----

// LaunchInfoDataType represents the launch extension data in an <info> response.
// RFC 8334 Section 5.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-5.3
type LaunchInfoDataType struct {
	InfoData LaunchInfoData `xml:"urn:ietf:params:xml:ns:launch-1.0 infData"`
}

// LaunchInfoData contains the phase, application ID, status and (when
// includeMark was requested) the validated Mark of a launch application.
type LaunchInfoData struct {
	Phase         LaunchPhase  `xml:"phase"`
	ApplicationID string       `xml:"applicationID,omitempty"`
	Status        LaunchStatus `xml:"status,omitempty"`
	Mark          *Mark        `xml:"urn:ietf:params:xml:ns:mark-1.0 mark,omitempty"`
}

// LaunchStatus represents the status of a launch application.
type LaunchStatus struct {
	Value  string `xml:",chardata"`
	Status string `xml:"s,attr"`
}
