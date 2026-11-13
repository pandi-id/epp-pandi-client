package frames

import "fmt"

// Internationalized Domain Name (IDN) extensions.
//
// There is no single IETF standard for signalling the IDN table/language of
// a registration. The two shapes most registries use are:
//
//   - idn-1.0 (draft-ietf-eppext-idnmap, used by CentralNic, Donuts/Identity
//     Digital, many ccTLDs): <idn:data><idn:table>…</idn:table><idn:uname>…</idn:uname></idn:data>
//     https://datatracker.ietf.org/doc/html/draft-ietf-eppext-idnmap-02
//   - idnLang-1.0 (Verisign .com/.net/.tv/.cc and Verisign-backed ccTLDs):
//     <idnLang:tag>LANG</idnLang:tag>
//     https://www.verisign.com/assets/epp-sdk/verisign_epp-extension_idn-lang_v01.html
//
// Request only the one the registry advertises in its greeting.
const (
	NameSpaceIDN10     = "urn:ietf:params:xml:ns:idn-1.0"
	NameSpaceIDNLang10 = "http://www.verisign.com/epp/idnLang-1.0"
)

// ---- idn-1.0 (draft-ietf-eppext-idnmap) ----

// IDNData is the <idn:data> element: the IDN table identifier (language or
// script tag, e.g. "zh-CN", "ar", "Latn") and optionally the U-label.
type IDNData struct {
	Table string `xml:"table"`
	UName string `xml:"uname,omitempty"`
}

// IDNExtensionCreateType carries <idn:data> in a domain <create>.
// draft-ietf-eppext-idnmap Section 3.2.1.
type IDNExtensionCreateType struct {
	Data IDNData `xml:"urn:ietf:params:xml:ns:idn-1.0 data"`
}

// Validate requires the table identifier.
func (i IDNExtensionCreateType) Validate() error {
	if i.Data.Table == "" {
		return fmt.Errorf("idn: table is required")
	}
	return nil
}

// NewIDNCreate builds the idn-1.0 create extension.
func NewIDNCreate(table, uname string) IDNExtensionCreateType {
	return IDNExtensionCreateType{Data: IDNData{Table: table, UName: uname}}
}

// IDNInfoDataType is <idn:data> in a domain <info> response.
// The namespace is omitted from the tag so it decodes regardless of prefix.
type IDNInfoDataType struct {
	Data IDNData `xml:"data"`
}

// ---- idnLang-1.0 (Verisign) ----

// IDNLangExtensionType carries <idnLang:tag> in a domain <create>.
type IDNLangExtensionType struct {
	Tag string `xml:"http://www.verisign.com/epp/idnLang-1.0 tag"`
}

// Validate requires a language tag.
func (i IDNLangExtensionType) Validate() error {
	if i.Tag == "" {
		return fmt.Errorf("idnLang: tag is required")
	}
	return nil
}

// NewIDNLang builds the Verisign idnLang create extension (e.g. "CHI", "JPN", "de").
func NewIDNLang(tag string) IDNLangExtensionType { return IDNLangExtensionType{Tag: tag} }
