package frames

// DomainCreateType implements the EPP <create> command for domain objects.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
//
// The Extension field carries an optional DNSSEC or launch extension inside
// <command><extension>...</extension></command>, as a sibling of <create>.
// Use DNSSECExtensionCreateType or LaunchExtensionCreateType as the value.
type DomainCreateType struct {
	Create    DomainCreate    `xml:"urn:ietf:params:xml:ns:domain-1.0 command>create>create"`
	Extension *ExtensionBlock `xml:"command>extension,omitempty"`
}

// ExtensionBlock wraps any extension payload that sits inside
// <command><extension>...</extension></command>.
// Assign one of the typed extension structs (e.g. DNSSECExtensionCreateType,
// LaunchExtensionCreateSunriseType, etc.) to the Value field.
type ExtensionBlock struct {
	Value interface{} `xml:",any,omitempty"`
}

// DomainCreate represents a domain create command.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
type DomainCreate struct {
	Name       string     `xml:"name"`
	Period     Period     `xml:"period,omitempty"`
	NameServer NameServer `xml:"ns,omitempty"`
	Registrant string     `xml:"registrant,omitempty"`
	Contacts   []Contact  `xml:"contact,omitempty"`
	AuthInfo   *AuthInfo  `xml:"authInfo,omitempty"`
}

// PeriodUnit represents valid EPP period unit values.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
type PeriodUnit string

const (
	PeriodUnitYear  PeriodUnit = "y"
	PeriodUnitMonth PeriodUnit = "m"
)

// Period represents the period unit and value.
// RFC 5731 Section 3.2.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.1
type Period struct {
	Value int        `xml:",chardata"`
	Unit  PeriodUnit `xml:"unit,attr"`
}

// NameServer represents a name server for a domain.
// RFC 5731 Section 1.1: https://www.rfc-editor.org/rfc/rfc5731.html#section-1.1
type NameServer struct {
	HostObject    []string        `xml:"hostObj,omitempty"`
	HostAttribute []HostAttribute `xml:"hostAttr,omitempty"`
}

// HostAttribute represents attributes for a host for a domain.
type HostAttribute struct {
	HostName    string        `xml:"hostName"`
	HostAddress []HostAddress `xml:"hostAddr"`
}

// Contact represents a contact for a domain.
type Contact struct {
	Name string `xml:",chardata"`
	Type string `xml:"type,attr"`
}

func (d *DomainCreateType) SetDomain(domain string) {
	d.Create.Name = domain
}

func (d *DomainCreateType) SetPeriod(period Period) {
	d.Create.Period = period
}

func (d *DomainCreateType) SetRegistrant(registrant string) {
	d.Create.Registrant = registrant
}

func (d *DomainCreateType) AddContact(contact Contact) {
	d.Create.Contacts = append(d.Create.Contacts, contact)
}

func (d *DomainCreateType) SetAuthInfo(password string) {
	AuthInfo := AuthInfo{}
	AuthInfo.Password = password
	d.Create.AuthInfo = &AuthInfo
}

// AddNameServer adds a hostObj (name-only) nameserver to the domain create command.
func (d *DomainCreateType) AddAddr(host string) {
	d.Create.NameServer.HostObject = append(d.Create.NameServer.HostObject, host)
}

// AddHostObject adds a hostAttr (name + IP addresses) nameserver to the domain create command.
func (d *DomainCreateType) AddHostObject(host HostAttribute) {
	d.Create.NameServer.HostAttribute = append(d.Create.NameServer.HostAttribute, host)
}

// SetExtension attaches an extension payload (DNSSEC, Launch, etc.) to the command.
// The value must be a struct with proper XML namespace tags, e.g. DNSSECExtensionCreateType.
func (d *DomainCreateType) SetExtension(ext interface{}) {
	d.Extension = &ExtensionBlock{Value: ext}
}

// AddDnssec is a convenience wrapper for SetExtension with a DNSSEC create extension.
// RFC 5910 Section 5.2: https://www.rfc-editor.org/rfc/rfc5910.html#section-5.2
func (d *DomainCreateType) AddDnssec(dnssec DNSSECExtensionCreateType) {
	d.SetExtension(dnssec)
}
