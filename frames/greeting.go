package frames

import (
	"encoding/xml"
	"time"
)

// Greeting represents the EPP <greeting> the server sends after the transport
// connection is established and in reply to <hello>.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
type Greeting struct {
	XMLName     xml.Name    `xml:"urn:ietf:params:xml:ns:epp-1.0 epp"`
	ServerID    string      `xml:"greeting>svID"`
	ServerDate  time.Time   `xml:"greeting>svDate"`
	ServiceMenu ServiceMenu `xml:"greeting>svcMenu"`
	DCP         *DCP        `xml:"greeting>dcp,omitempty"`
}

// DCP is the server's Data Collection Policy.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
type DCP struct {
	Access     DCPAccess      `xml:"access"`
	Statements []DCPStatement `xml:"statement"`
	Expiry     *DCPExpiry     `xml:"expiry,omitempty"`
}

// DCPAccess describes what data the server makes available; exactly one child is present.
type DCPAccess struct {
	All              *EmptyTag `xml:"all,omitempty"`
	None             *EmptyTag `xml:"none,omitempty"`
	Null             *EmptyTag `xml:"null,omitempty"`
	Other            *EmptyTag `xml:"other,omitempty"`
	Personal         *EmptyTag `xml:"personal,omitempty"`
	PersonalAndOther *EmptyTag `xml:"personalAndOther,omitempty"`
}

// DCPStatement is one purpose/recipient/retention statement.
type DCPStatement struct {
	Purpose   DCPPurpose   `xml:"purpose"`
	Recipient DCPRecipient `xml:"recipient"`
	Retention DCPRetention `xml:"retention"`
}

// DCPPurpose lists why data is collected.
type DCPPurpose struct {
	Admin   *EmptyTag `xml:"admin,omitempty"`
	Contact *EmptyTag `xml:"contact,omitempty"`
	Other   *EmptyTag `xml:"other,omitempty"`
	Prov    *EmptyTag `xml:"prov,omitempty"`
}

// DCPRecipient lists who may receive the data.
type DCPRecipient struct {
	Other     *EmptyTag `xml:"other,omitempty"`
	Ours      *DCPOurs  `xml:"ours,omitempty"`
	Public    *EmptyTag `xml:"public,omitempty"`
	Same      *EmptyTag `xml:"same,omitempty"`
	Unrelated *EmptyTag `xml:"unrelated,omitempty"`
}

// DCPOurs is the <ours> recipient with an optional description.
type DCPOurs struct {
	RecDesc string `xml:"recDesc,omitempty"`
}

// DCPRetention says how long data is kept; exactly one child is present.
type DCPRetention struct {
	Business   *EmptyTag `xml:"business,omitempty"`
	Indefinite *EmptyTag `xml:"indefinite,omitempty"`
	Legal      *EmptyTag `xml:"legal,omitempty"`
	None       *EmptyTag `xml:"none,omitempty"`
	Stated     *EmptyTag `xml:"stated,omitempty"`
}

// DCPExpiry is the optional policy expiry (absolute or relative).
type DCPExpiry struct {
	Absolute *time.Time `xml:"absolute,omitempty"`
	Relative string     `xml:"relative,omitempty"` // xsd:duration
}

// ServiceMenu lists the protocol versions, languages, object mappings and
// extensions the server supports. A client MUST only request services from
// this menu in <login> (RFC 5730 Section 2.9.1.1).
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
type ServiceMenu struct {
	Versions      []string `xml:"version"`
	Languages     []string `xml:"lang"`
	ObjectURIs    []string `xml:"objURI"`
	ExtensionURIs []string `xml:"svcExtension>extURI"`
}

// SupportsObject reports whether the server advertised the given object URI.
func (m ServiceMenu) SupportsObject(uri string) bool { return contains(m.ObjectURIs, uri) }

// SupportsExtension reports whether the server advertised the given extension URI.
func (m ServiceMenu) SupportsExtension(uri string) bool { return contains(m.ExtensionURIs, uri) }

// SupportsLanguage reports whether the server advertised the given language tag.
func (m ServiceMenu) SupportsLanguage(lang string) bool { return contains(m.Languages, lang) }

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// ParseGreeting decodes a raw greeting frame.
// RFC 5730 Section 2.4: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.4
func ParseGreeting(raw []byte) (*Greeting, error) {
	var g Greeting
	if err := xml.Unmarshal(raw, &g); err != nil {
		return nil, err
	}
	return &g, nil
}
