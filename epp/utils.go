package epp

import (
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"net"
	"time"

	"github.com/al0fayz/epp-pandi-client/frames"

	"aqwari.net/xml/xmltree"
)

const (
	rootLocalName = "epp"
)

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

	err := conn.SetWriteDeadline(time.Now().Add(timeout))
	if err != nil {
		return err
	}

	err = binary.Write(conn, binary.BigEndian, uint32(totalSize))
	if err != nil {
		return err
	}

	_, err = conn.Write(data)
	if err != nil {
		return err
	}

	return nil
}

// ServerXMLAttributes defines the default attributes from the server response.
func ServerXMLAttributes() []xml.Attr {
	return []xml.Attr{
		{
			Name: xml.Name{
				Space: "",
				Local: "xmlns",
			},
			Value: "urn:ietf:params:xml:ns:epp-1.0",
		},
		{
			Name: xml.Name{
				Space: "",
				Local: "xmlns:xsi",
			},
			Value: "http://www.w3.org/2001/XMLSchema-instance",
		},
		{
			Name: xml.Name{
				Space: "",
				Local: "xsi:schemaLocation",
			},
			Value: "urn:ietf:params:xml:ns:epp-1.0 epp-1.0.xsd",
		},
	}
}

// ClientXMLAttributes defines the default attributes in the client request.
func ClientXMLAttributes() []xml.Attr {
	return []xml.Attr{
		{
			Name: xml.Name{
				Space: "",
				Local: "xmlns",
			},
			Value: frames.NameSpaceEPP10,
		},
	}
}

// Encode will take a type that can be marshalled to XML, add the EPP starting
// tag for all registered namespaces, inject clTRID if generator is provided, and return the XML as a byte slice.
func Encode(data interface{}, xmlAttributes []xml.Attr) ([]byte, error) {
	return EncodeWithTxnID(data, xmlAttributes, "")
}

// EncodeWithTxnID encodes EPP command with optional transaction ID injection.
func EncodeWithTxnID(data interface{}, xmlAttributes []xml.Attr, txnID string) ([]byte, error) {
	b, err := xml.Marshal(data)
	if err != nil {
		return nil, err
	}

	document, err := xmltree.Parse(b)
	if err != nil {
		return nil, err
	}

	if err := addNameSpaceAlias(document, false); err != nil {
		return nil, err
	}

	if txnID != "" {
		injectClientTransactionID(document, txnID)
	}

	document.StartElement = xml.StartElement{
		Name: xml.Name{
			Space: "",
			Local: rootLocalName,
		},
		Attr: xmlAttributes,
	}

	xmlBytes := xmltree.MarshalIndent(document, "", "\t")
	xmlBytes = append([]byte(xml.Header), xmlBytes...)

	return xmlBytes, nil
}

func injectClientTransactionID(document *xmltree.Element, txnID string) {
	commandElem := findElementByName(document, "command")
	if commandElem == nil {
		return
	}

	clTRIDElem := &xmltree.Element{
		StartElement: xml.StartElement{
			Name: xml.Name{Local: "clTRID"},
		},
		Content: []byte(txnID),
	}

	commandElem.Children = append(commandElem.Children, *clTRIDElem)
}

func findElementByName(elem *xmltree.Element, name string) *xmltree.Element {
	if elem.Name.Local == name {
		return elem
	}
	for i := range elem.Children {
		if found := findElementByName(&elem.Children[i], name); found != nil {
			return found
		}
	}
	return nil
}

// namespaceAliases maps every XML namespace this client can emit to the
// prefix used on the wire. Any new extension namespace MUST be registered here,
// otherwise Encode returns ErrUnknownNamespace.
var namespaceAliases = map[string]string{
	frames.NameSpaceDomain:   "domain",
	frames.NameSpaceHost:     "host",
	frames.NameSpaceContact:  "contact",
	frames.NameSpaceDNSSEC10: "secDNS",
	frames.NameSpaceDNSSEC11: "secDNS",
	frames.NameSpaceIIS12:    "iis",
	frames.NameSpaceRGP10:    "rgp",
	frames.NameSpaceLaunch10: "launch",
}

// ErrUnknownNamespace is returned by Encode when a frame uses an XML namespace
// that has no registered prefix.
var ErrUnknownNamespace = errors.New("epp: unknown XML namespace (register it in namespaceAliases)")

// addNameSpaceAlias walks the XML tree; for every element whose Name.Space is
// set it prefixes the local name with the registered alias and declares the
// xmlns:alias attribute on the outermost such element.
func addNameSpaceAlias(document *xmltree.Element, nsAdded bool) error {
	if document.Name.Space != "" {
		alias, ok := namespaceAliases[document.Name.Space]
		if !ok {
			return fmt.Errorf("%w: %q", ErrUnknownNamespace, document.Name.Space)
		}

		if !nsAdded {
			document.SetAttr("", "xmlns:"+alias, document.Name.Space)
			// Namespace alias is now declared; children only need the prefix.
			nsAdded = true
		}

		document.Name.Local = alias + ":" + document.Name.Local
	}

	for i := range document.Children {
		if err := addNameSpaceAlias(&document.Children[i], nsAdded); err != nil {
			return err
		}
	}

	return nil
}
