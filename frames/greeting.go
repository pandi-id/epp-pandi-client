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
