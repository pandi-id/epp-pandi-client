package frames

import "time"

// Greeting represents the EPP server greeting sent upon connection or in response to <hello>.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
//
// The greeting carries the server identity, current date/time, supported protocol
// versions, languages, object namespaces, and the Data Collection Policy (DCP).
type Greeting struct {
	ServerName  string      `xml:"greeting>svID"`
	ServerDate  time.Time   `xml:"greeting>svDate"`
	ServiceMenu ServiceMenu `xml:"greeting>svcMenu"`
	DCP         *DCP        `xml:"greeting>dcp,omitempty"`
}

// ServiceMenu describes the protocol versions, languages, and object URIs the server supports.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
type ServiceMenu struct {
	Versions   []string           `xml:"version"`
	Languages  []string           `xml:"lang"`
	ObjectURIs []string           `xml:"objURI"`
	Extensions *ServiceExtensions `xml:"svcExtension,omitempty"`
}

// ServiceExtensions lists the extension URIs the server supports.
type ServiceExtensions struct {
	ExtURIs []string `xml:"extURI"`
}

// DCP represents the Data Collection Policy block in the server greeting.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
type DCP struct {
	Access    DCPAccess      `xml:"access"`
	Statement []DCPStatement `xml:"statement"`
}

// DCPAccess describes what data the server makes available.
// Exactly one child element must be present.
type DCPAccess struct {
	All                *EmptyTag `xml:"all,omitempty"`
	None               *EmptyTag `xml:"none,omitempty"`
	Null               *EmptyTag `xml:"null,omitempty"`
	Other              *EmptyTag `xml:"other,omitempty"`
	Personal           *EmptyTag `xml:"personal,omitempty"`
	PersonalAndOther   *EmptyTag `xml:"personalAndOther,omitempty"`
}

// DCPStatement describes one data-use statement in the DCP.
type DCPStatement struct {
	Purpose   DCPPurpose   `xml:"purpose"`
	Recipient DCPRecipient `xml:"recipient"`
	Retention DCPRetention `xml:"retention"`
}

// DCPPurpose describes why data is collected. One or more child elements must be present.
type DCPPurpose struct {
	Admin   *EmptyTag `xml:"admin,omitempty"`
	Contact *EmptyTag `xml:"contact,omitempty"`
	Other   *EmptyTag `xml:"other,omitempty"`
	Prov    *EmptyTag `xml:"prov,omitempty"`
}

// DCPRecipient describes who may receive the collected data.
type DCPRecipient struct {
	Other     *EmptyTag `xml:"other,omitempty"`
	Ours      *DCPOurs  `xml:"ours,omitempty"`
	Public    *EmptyTag `xml:"public,omitempty"`
	Same      *EmptyTag `xml:"same,omitempty"`
	Unrelated *EmptyTag `xml:"unrelated,omitempty"`
}

// DCPOurs indicates data is shared only within the server operator's own organisation.
type DCPOurs struct {
	RecDesc string `xml:"recDesc,omitempty"`
}

// DCPRetention describes how long the data is retained.
// Exactly one child element must be present.
type DCPRetention struct {
	Business   *EmptyTag `xml:"business,omitempty"`
	Indefinite *EmptyTag `xml:"indefinite,omitempty"`
	Legal      *EmptyTag `xml:"legal,omitempty"`
	None       *EmptyTag `xml:"none,omitempty"`
	Stated     *EmptyTag `xml:"stated,omitempty"`
}
