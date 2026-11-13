package frames

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"strings"
	"time"
)

// Trademark Clearinghouse (TMCH) namespaces.
// RFC 7848: https://www.rfc-editor.org/rfc/rfc7848.html
const (
	NameSpaceMark10       = "urn:ietf:params:xml:ns:mark-1.0"
	NameSpaceSignedMark10 = "urn:ietf:params:xml:ns:signedMark-1.0"
	NameSpaceXMLDSig      = "http://www.w3.org/2000/09/xmldsig#"
)

// ---- Mark (RFC 7848 Section 2.2) ----

// Mark is the <mark:mark> element: one or more trademark, treaty/statute or
// court records that establish a right to a label.
// RFC 7848 Section 2.2: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.2
type Mark struct {
	Trademarks       []Trademark       `xml:"trademark,omitempty"`
	TreatyOrStatutes []TreatyOrStatute `xml:"treatyOrStatute,omitempty"`
	Courts           []Court           `xml:"court,omitempty"`
}

// Labels returns every label (A-label) covered by any record in the mark.
func (m Mark) Labels() []string {
	var out []string
	for _, t := range m.Trademarks {
		out = append(out, t.Labels...)
	}
	for _, t := range m.TreatyOrStatutes {
		out = append(out, t.Labels...)
	}
	for _, c := range m.Courts {
		out = append(out, c.Labels...)
	}
	return out
}

// Covers reports whether label is listed in the mark (case-insensitive).
func (m Mark) Covers(label string) bool {
	label = strings.ToLower(label)
	for _, l := range m.Labels() {
		if strings.ToLower(l) == label {
			return true
		}
	}
	return false
}

// Trademark is a registered trademark record.
// RFC 7848 Section 2.2.1: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.2.1
type Trademark struct {
	ID               string        `xml:"id"`
	MarkName         string        `xml:"markName"`
	Holders          []MarkHolder  `xml:"holder"`
	Contacts         []MarkContact `xml:"contact,omitempty"`
	Jurisdiction     string        `xml:"jurisdiction"`
	Classes          []int         `xml:"class,omitempty"`
	Labels           []string      `xml:"label,omitempty"`
	GoodsAndServices string        `xml:"goodsAndServices"`
	ApID             string        `xml:"apId,omitempty"`
	ApDate           *time.Time    `xml:"apDate,omitempty"`
	RegNum           string        `xml:"regNum"`
	RegDate          time.Time     `xml:"regDate"`
	ExDate           *time.Time    `xml:"exDate,omitempty"`
}

// TreatyOrStatute is a mark protected by treaty or statute.
// RFC 7848 Section 2.2.2: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.2.2
type TreatyOrStatute struct {
	ID               string           `xml:"id"`
	MarkName         string           `xml:"markName"`
	Holders          []MarkHolder     `xml:"holder"`
	Contacts         []MarkContact    `xml:"contact,omitempty"`
	Protections      []MarkProtection `xml:"protection"`
	Labels           []string         `xml:"label,omitempty"`
	GoodsAndServices string           `xml:"goodsAndServices"`
	RefNum           string           `xml:"refNum"`
	ProDate          time.Time        `xml:"proDate"`
	Title            string           `xml:"title"`
	ExecDate         time.Time        `xml:"execDate"`
}

// MarkProtection is the <mark:protection> element of a treaty/statute record.
type MarkProtection struct {
	CC      string   `xml:"cc"`
	Region  string   `xml:"region,omitempty"`
	Rulings []string `xml:"ruling,omitempty"`
}

// Court is a mark validated by a court.
// RFC 7848 Section 2.2.3: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.2.3
type Court struct {
	ID               string        `xml:"id"`
	MarkName         string        `xml:"markName"`
	Holders          []MarkHolder  `xml:"holder"`
	Contacts         []MarkContact `xml:"contact,omitempty"`
	Labels           []string      `xml:"label,omitempty"`
	GoodsAndServices string        `xml:"goodsAndServices"`
	RefNum           string        `xml:"refNum"`
	ProDate          time.Time     `xml:"proDate"`
	CC               string        `xml:"cc"`
	Regions          []string      `xml:"region,omitempty"`
	CourtName        string        `xml:"courtName"`
}

// MarkHolderEntitlement is the "entitlement" attribute of <mark:holder>.
type MarkHolderEntitlement string

const (
	MarkHolderOwner    MarkHolderEntitlement = "owner"
	MarkHolderAssignee MarkHolderEntitlement = "assignee"
	MarkHolderLicensee MarkHolderEntitlement = "licensee"
)

// MarkHolder is the <mark:holder> element.
// RFC 7848 Section 2.2.4: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.2.4
type MarkHolder struct {
	Entitlement MarkHolderEntitlement `xml:"entitlement,attr"`
	Name        string                `xml:"name,omitempty"`
	Org         string                `xml:"org,omitempty"`
	Addr        MarkAddr              `xml:"addr"`
	Voice       *E164Type             `xml:"voice,omitempty"`
	Fax         *E164Type             `xml:"fax,omitempty"`
	Email       string                `xml:"email,omitempty"`
}

// MarkContactType is the "type" attribute of <mark:contact>.
type MarkContactType string

const (
	MarkContactOwner      MarkContactType = "owner"
	MarkContactAgent      MarkContactType = "agent"
	MarkContactThirdParty MarkContactType = "thirdparty"
)

// MarkContact is the <mark:contact> element.
// RFC 7848 Section 2.2.5: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.2.5
type MarkContact struct {
	Type  MarkContactType `xml:"type,attr"`
	Name  string          `xml:"name"`
	Org   string          `xml:"org,omitempty"`
	Addr  MarkAddr        `xml:"addr"`
	Voice E164Type        `xml:"voice"`
	Fax   *E164Type       `xml:"fax,omitempty"`
	Email string          `xml:"email"`
}

// MarkAddr is the <mark:addr> element (1–3 street lines, city, sp, pc, cc).
type MarkAddr struct {
	Street []string `xml:"street"`
	City   string   `xml:"city"`
	SP     string   `xml:"sp,omitempty"`
	PC     string   `xml:"pc,omitempty"`
	CC     string   `xml:"cc"`
}

// ---- Signed mark (RFC 7848 Section 2.3) ----

// SignedMark is the <smd:signedMark> element: a Mark plus validity window,
// issuer information and an XML digital signature from the TMCH validator.
// RFC 7848 Section 2.3: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.3
//
// This type is used for decoding (SMD files, launch info responses). The
// signature is kept verbatim and is NOT verified by this library; the
// registry verifies it against the ICANN TMCH certificate chain.
type SignedMark struct {
	XMLName    xml.Name       `xml:"urn:ietf:params:xml:ns:signedMark-1.0 signedMark"`
	ID         string         `xml:"id,attr"`
	IssuerInfo MarkIssuerInfo `xml:"issuerInfo"`
	NotBefore  time.Time      `xml:"notBefore"`
	NotAfter   time.Time      `xml:"notAfter"`
	Mark       Mark           `xml:"urn:ietf:params:xml:ns:mark-1.0 mark"`
	Signature  *XMLSignature  `xml:"http://www.w3.org/2000/09/xmldsig# Signature"`
}

// MarkIssuerInfo is the <smd:issuerInfo> element.
type MarkIssuerInfo struct {
	IssuerID string    `xml:"issuerID,attr"`
	Org      string    `xml:"org"`
	Email    string    `xml:"email"`
	URL      string    `xml:"url,omitempty"`
	Voice    *E164Type `xml:"voice,omitempty"`
}

// XMLSignature holds the raw <ds:Signature> body.
type XMLSignature struct {
	InnerXML string `xml:",innerxml"`
}

// ValidAt returns an error if the signed mark is not valid at t.
func (s SignedMark) ValidAt(t time.Time) error {
	if t.Before(s.NotBefore) {
		return fmt.Errorf("signed mark %s not valid before %s", s.ID, s.NotBefore.Format(time.RFC3339))
	}
	if t.After(s.NotAfter) {
		return fmt.Errorf("signed mark %s expired at %s", s.ID, s.NotAfter.Format(time.RFC3339))
	}
	return nil
}

// Covers reports whether the mark lists label.
func (s SignedMark) Covers(label string) bool { return s.Mark.Covers(label) }

// EncodedSignedMark is the <smd:encodedSignedMark> element: the base64 form of
// a signed mark, which is what registrars send in a sunrise <create>.
// RFC 7848 Section 2.4: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.4
type EncodedSignedMark struct {
	Encoding string `xml:"encoding,attr,omitempty"` // "base64"
	Value    string `xml:",chardata"`
}

// NewEncodedSignedMark wraps base64 SMD content (whitespace is removed).
func NewEncodedSignedMark(b64 string) *EncodedSignedMark {
	return &EncodedSignedMark{Encoding: "base64", Value: stripWhitespace(b64)}
}

// ---- SMD file parsing ----

// SMD is a parsed Signed Mark Data file as downloaded from the TMCH.
type SMD struct {
	// Encoded is the base64 payload (no whitespace), ready for EncodedSignedMark.
	Encoded string
	// SignedMark is the decoded <smd:signedMark>.
	SignedMark *SignedMark
	// Header holds the "Key: value" lines that precede the encoded block in
	// an SMD file (Marks, smdID, U-labels, A-labels, Validation, Expiration...).
	Header map[string]string
}

const (
	smdBegin = "-----BEGIN ENCODED SMD-----"
	smdEnd   = "-----END ENCODED SMD-----"
)

// ParseSMD accepts any of: a TMCH .smd file (header lines plus a
// -----BEGIN ENCODED SMD----- block), bare base64, or raw <smd:signedMark>
// XML. It returns the base64 payload and the decoded signed mark.
// RFC 7848 Section 2.4: https://www.rfc-editor.org/rfc/rfc7848.html#section-2.4
func ParseSMD(data []byte) (*SMD, error) {
	text := strings.TrimSpace(string(data))
	out := &SMD{Header: map[string]string{}}

	switch {
	case strings.Contains(text, smdBegin):
		i := strings.Index(text, smdBegin)
		j := strings.Index(text, smdEnd)
		if j < 0 || j < i {
			return nil, fmt.Errorf("smd: missing %q", smdEnd)
		}
		for _, line := range strings.Split(text[:i], "\n") {
			if k, v, ok := strings.Cut(line, ":"); ok {
				out.Header[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
		}
		out.Encoded = stripWhitespace(text[i+len(smdBegin) : j])
	case strings.HasPrefix(text, "<"):
		out.Encoded = base64.StdEncoding.EncodeToString([]byte(text))
	default:
		out.Encoded = stripWhitespace(text)
	}

	raw, err := base64.StdEncoding.DecodeString(out.Encoded)
	if err != nil {
		return nil, fmt.Errorf("smd: base64 decode: %w", err)
	}
	var sm SignedMark
	if err := xml.Unmarshal(raw, &sm); err != nil {
		return nil, fmt.Errorf("smd: decode signedMark: %w", err)
	}
	if sm.ID == "" {
		return nil, fmt.Errorf("smd: decoded XML is not a <smd:signedMark>")
	}
	out.SignedMark = &sm
	return out, nil
}

func stripWhitespace(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case ' ', '\n', '\r', '\t':
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
