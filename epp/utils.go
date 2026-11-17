package epp

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"strings"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

const rootLocalName = "epp"

// WriteMessage writes one EPP frame (4-byte big-endian length header that
// includes itself, followed by data) with a 10 second write deadline.
// RFC 5734 Section 4: https://www.rfc-editor.org/rfc/rfc5734.html#section-4
func WriteMessage(conn net.Conn, data []byte) error {
	return writeMessage(conn, data, 10*time.Second)
}

func writeMessage(conn net.Conn, data []byte, timeout time.Duration) error {
	contentSize := len(data)
	headerSize := binary.Size(uint32(contentSize))
	totalSize := contentSize + headerSize

	if totalSize > math.MaxUint32 {
		return errors.New("content is too large")
	}

	if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	if err := binary.Write(conn, binary.BigEndian, uint32(totalSize)); err != nil {
		return err
	}
	_, err := conn.Write(data)
	return err
}

// ServerXMLAttributes defines the default attributes from the server response.
func ServerXMLAttributes() []xml.Attr {
	return []xml.Attr{
		{Name: xml.Name{Local: "xmlns"}, Value: frames.NameSpaceEPP10},
		{Name: xml.Name{Local: "xmlns:xsi"}, Value: "http://www.w3.org/2001/XMLSchema-instance"},
		{Name: xml.Name{Local: "xsi:schemaLocation"}, Value: "urn:ietf:params:xml:ns:epp-1.0 epp-1.0.xsd"},
	}
}

// ClientXMLAttributes defines the default attributes in the client request.
func ClientXMLAttributes() []xml.Attr {
	return []xml.Attr{
		{Name: xml.Name{Local: "xmlns"}, Value: frames.NameSpaceEPP10},
	}
}

// namespaceAliases maps every XML namespace this client can emit to the
// prefix used on the wire. Any new extension namespace MUST be registered here,
// otherwise Encode returns ErrUnknownNamespace.
var namespaceAliases = map[string]string{
	frames.NameSpaceDomain:       "domain",
	frames.NameSpaceHost:         "host",
	frames.NameSpaceContact:      "contact",
	frames.NameSpaceDNSSEC10:     "secDNS",
	frames.NameSpaceDNSSEC11:     "secDNS",
	frames.NameSpaceIIS12:        "iis",
	frames.NameSpaceRGP10:        "rgp",
	frames.NameSpaceLaunch10:     "launch",
	frames.NameSpaceFee10:        "fee",
	frames.NameSpaceFee021:       "fee",
	frames.NameSpaceMark10:       "mark",
	frames.NameSpaceSignedMark10: "smd",
	frames.NameSpaceIDN10:        "idn",
	frames.NameSpaceIDNLang10:    "idnLang",
}

// ErrUnknownNamespace is returned by Encode when a frame uses an XML namespace
// that has no registered prefix.
var ErrUnknownNamespace = errors.New("epp: unknown XML namespace (register it in namespaceAliases)")

// Encode marshals an EPP command frame, wraps it in <epp xmlns=...>, and
// rewrites every namespaced element to use its registered prefix
// (domain:, contact:, secDNS:, …) with the xmlns:prefix declaration on the
// outermost element of each namespace.
// RFC 5730 Section 2: https://www.rfc-editor.org/rfc/rfc5730.html#section-2
func Encode(data interface{}, xmlAttributes []xml.Attr) ([]byte, error) {
	return EncodeWithTxnID(data, xmlAttributes, "")
}

// EncodeWithTxnID is Encode plus injection of <clTRID> as the last child of
// <command> when txnID is non-empty.
// RFC 5730 Section 2.5: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.5
func EncodeWithTxnID(data interface{}, xmlAttributes []xml.Attr, txnID string) ([]byte, error) {
	b, err := xml.Marshal(data)
	if err != nil {
		return nil, err
	}

	root, err := parseTree(b)
	if err != nil {
		return nil, err
	}

	if err := applyNamespaceAliases(root, ""); err != nil {
		return nil, err
	}

	if txnID != "" {
		if cmd := root.find("command"); cmd != nil {
			cmd.children = append(cmd.children, &node{name: "clTRID", text: txnID})
		}
	}

	root.name = rootLocalName
	root.attrs = root.attrs[:0]
	for _, a := range xmlAttributes {
		root.attrs = append(root.attrs, attr{name: a.Name.Local, value: a.Value})
	}

	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	root.write(&buf, 0)
	return buf.Bytes(), nil
}

// node is a minimal XML element tree used for the namespace rewrite.
type node struct {
	name     string // local name, prefixed once aliases are applied
	space    string // namespace URI as resolved by the decoder
	attrs    []attr
	children []*node
	text     string
}

type attr struct {
	name  string
	value string
}

// parseTree builds a node tree from the output of xml.Marshal. xmlns
// declarations are dropped; they are re-created from the resolved namespaces.
func parseTree(b []byte) (*node, error) {
	dec := xml.NewDecoder(bytes.NewReader(b))
	var stack []*node
	var root *node
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &node{name: t.Name.Local, space: t.Name.Space}
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" || a.Name.Local == "xmlns" {
					continue
				}
				n.attrs = append(n.attrs, attr{name: a.Name.Local, value: a.Value})
			}
			if len(stack) == 0 {
				root = n
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, n)
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(t)
			}
		}
	}
	if root == nil {
		return nil, errors.New("epp: marshalled frame has no root element")
	}
	return root, nil
}

// applyNamespaceAliases prefixes every namespaced element and declares
// xmlns:prefix on the outermost element whose namespace differs from the
// enclosing declared namespace, so nested extensions (e.g. mark inside launch)
// each get their own declaration.
func applyNamespaceAliases(n *node, declared string) error {
	if n.space != "" {
		alias, ok := namespaceAliases[n.space]
		if !ok {
			return fmt.Errorf("%w: %q", ErrUnknownNamespace, n.space)
		}
		if n.space != declared {
			n.attrs = append([]attr{{name: "xmlns:" + alias, value: n.space}}, n.attrs...)
			declared = n.space
		}
		n.name = alias + ":" + n.name
	}
	for _, c := range n.children {
		if err := applyNamespaceAliases(c, declared); err != nil {
			return err
		}
	}
	return nil
}

func (n *node) find(local string) *node {
	if n.name == local {
		return n
	}
	for _, c := range n.children {
		if f := c.find(local); f != nil {
			return f
		}
	}
	return nil
}

// write serialises the tree with tab indentation, one element per line,
// text-only elements inline, empty elements self-closed as "<x />".
func (n *node) write(buf *bytes.Buffer, depth int) {
	indent := strings.Repeat("\t", depth)
	buf.WriteString(indent)
	buf.WriteByte('<')
	buf.WriteString(n.name)
	for _, a := range n.attrs {
		buf.WriteByte(' ')
		buf.WriteString(a.name)
		buf.WriteString(`="`)
		_ = xml.EscapeText(buf, []byte(a.value))
		buf.WriteByte('"')
	}

	switch {
	case len(n.children) == 0 && n.text == "":
		buf.WriteString(" />\n")
	case len(n.children) == 0:
		buf.WriteByte('>')
		_ = xml.EscapeText(buf, []byte(n.text))
		buf.WriteString("</")
		buf.WriteString(n.name)
		buf.WriteString(">\n")
	default:
		buf.WriteString(">\n")
		for _, c := range n.children {
			c.write(buf, depth+1)
		}
		buf.WriteString(indent)
		buf.WriteString("</")
		buf.WriteString(n.name)
		buf.WriteString(">\n")
	}
}
