package epp

import (
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
	"time"

	"github.com/al0fayz/epp-pandi-client/frames"

	"aqwari.net/xml/xmltree"
)

const (
	rootLocalName = "epp"
)

// ReadMessage reads one full message from conn with proper error handling
// DEPRECATED: Use ReadEPPMessage from read.go instead for better error handling
func ReadMessage(conn net.Conn) ([]byte, error) {
	return ReadEPPMessage(conn)
}

// WriteMessage writes data to w with the correct header.
func WriteMessage(conn net.Conn, data []byte) error {
	// Begin by writing the len(b) as Big Endian uint32, including the
	// size of the content length header.
	// https://tools.ietf.org/html/rfc5734#section-4
	contentSize := len(data)
	headerSize := binary.Size(uint32(contentSize))
	totalSize := contentSize + headerSize

	// Bounds check.
	if totalSize > math.MaxUint32 {
		return errors.New("content is too large")
	}

	err := conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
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

// Encode will take a type that can be marshalled to XML, add the EPP staring
// tag for all registered namespaces and return the XML as a byte slice.
func Encode(data interface{}, xmlAttributes []xml.Attr) ([]byte, error) {
	// Marshal input data to XML, assume types implement required marshaling
	// tags and features.
	b, err := xml.Marshal(data)
	if err != nil {
		return nil, err
	}
	// fmt.Println(string(b))
	document, err := xmltree.Parse(b)
	if err != nil {
		return nil, err
	}

	addNameSpaceAlias(document, false)

	// Replace the document root element with a proper EPP tag.
	document.StartElement = xml.StartElement{
		Name: xml.Name{
			Space: "",
			Local: rootLocalName,
		},
		Attr: xmlAttributes,
	}

	// Marshal the xmltree after fixing name spaces and attributes.
	xmlBytes := xmltree.MarshalIndent(document, "", "\t")

	// Add XML header to the marshalled document.
	xmlBytes = append([]byte(xml.Header), xmlBytes...)

	// Adjust indentation to match expected EPP format
	xmlStr := string(xmlBytes)
	lines := strings.Split(xmlStr, "\n")

	for i, line := range lines {
		if i > 0 && len(line) > 0 && line[0] == '<' { // Skip XML header
			// Add base indentation tab
			lines[i] = "\t" + line
		}
	}

	// Fix indentation for domain:create elements and their children
	xmlStr = strings.Join(lines, "\n")

	// Move domain:create to same level as create
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t<domain:create", "\t\t<domain:create")
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t</domain:create>", "\t\t</domain:create>")

	// Fix indentation for all child elements inside domain:create - reduce by one tab
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t\t<domain:", "\t\t\t<domain:")
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t\t</domain:", "\t\t\t</domain:")

	// Fix deeper nesting (like hostObj and pw elements)
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t\t\t<domain:", "\t\t\t<domain:")
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t\t\t</domain:", "\t\t\t</domain:")

	// Additional fix for nested elements that might have extra indentation
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t\t<domain:hostObj>", "\t\t\t<domain:hostObj>")
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t\t</domain:hostObj>", "\t\t\t</domain:hostObj>")
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t\t<domain:pw>", "\t\t\t<domain:pw>")
	xmlStr = strings.ReplaceAll(xmlStr, "\t\t\t\t</domain:pw>", "\t\t\t</domain:pw>")

	lines = strings.Split(xmlStr, "\n")
	xmlBytes = []byte(strings.Join(lines, "\n"))

	return xmlBytes, nil
}

// addNameSpaceAlias will check each node/element in the XML tree and if the
// node has an xml.Name.Space value set an alias will be created and then added
// to all child nodes. The alias will only be setup for the root element.
func addNameSpaceAlias(document *xmltree.Element, nsAdded bool) *xmltree.Element {
	namespaceAliases := map[string]string{
		frames.NameSpaceDomain:   "domain",
		frames.NameSpaceHost:     "host",
		frames.NameSpaceContact:  "contact",
		frames.NameSpaceDNSSEC10: "sed",
		frames.NameSpaceDNSSEC11: "secDNS",
		frames.NameSpaceIIS12:    "iis",
		frames.NameSpaceRGP10:    "rgp",
	}

	if document.Name.Space != "" {
		alias, ok := namespaceAliases[document.Name.Space]
		if !ok {
			return nil
		}

		if !nsAdded {
			xmlns := fmt.Sprintf("xmlns:%s", alias)
			document.SetAttr("", xmlns, document.Name.Space)

			// Namespace alias is now added so flip to true to skip child
			// elements.
			nsAdded = true
		}

		document.Name.Local = fmt.Sprintf("%s:%s", alias, document.Name.Local)
	}

	for i, child := range document.Children {
		document.Children[i] = *addNameSpaceAlias(&child, nsAdded)
	}

	return document
}
