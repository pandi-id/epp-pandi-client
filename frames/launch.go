package frames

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

// LaunchExtensionCreateSunriseType carries signed mark data for domain creation during sunrise.
// RFC 8334 Section 3.3: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// During the sunrise phase the registrar includes a Signed Mark Data (SMD) file
// encoded in base64 to prove trademark eligibility.
type LaunchExtensionCreateSunriseType struct {
	Create LaunchCreateSunrise `xml:"urn:ietf:params:xml:ns:launch-1.0 create"`
}

// LaunchCreateSunrise represents the <launch:create> element for the sunrise phase.
type LaunchCreateSunrise struct {
	Phase      LaunchPhase `xml:"phase"`
	SignedMark string      `xml:"signedMark,omitempty"`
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
	Phase   LaunchPhase    `xml:"phase"`
	Notices []LaunchNotice `xml:"notice"`
}

// LaunchPhase represents the <launch:phase> element with a name attribute and optional sub-type.
// RFC 8334 Section 2.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-2.2
type LaunchPhase struct {
	Name    string `xml:",chardata"`
	SubType string `xml:"name,attr,omitempty"`
}

// LaunchNotice represents a TMCH claims notice for the claims phase create.
// RFC 8334 Section 3.3.2: https://www.rfc-editor.org/rfc/rfc8334.html#section-3.3
//
// NoticeID comes from the TMCH claims service lookup result.
// NotAfter is the RFC 3339 timestamp after which the notice expires.
// AcceptedDate is the RFC 3339 timestamp when the registrant accepted the notice.
type LaunchNotice struct {
	NoticeID     string `xml:"noticeID"`
	NotAfter     string `xml:"notAfter"`
	AcceptedDate string `xml:"acceptedDate"`
}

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
	Name     LaunchCDName `xml:"name"`
	ClaimKey string       `xml:"claimKey,omitempty"`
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

// LaunchInfoData contains the phase, application ID, and status of a launch application.
type LaunchInfoData struct {
	Phase         LaunchPhase  `xml:"phase"`
	ApplicationID string       `xml:"applicationID,omitempty"`
	Status        LaunchStatus `xml:"status,omitempty"`
}

// LaunchStatus represents the status of a launch application.
type LaunchStatus struct {
	Value  string `xml:",chardata"`
	Status string `xml:"s,attr"`
}
