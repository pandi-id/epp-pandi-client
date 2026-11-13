// Package frames defines the Go representations of EPP XML commands,
// responses and extensions.
//
// Types mirror the XSDs published by IANA for RFC 5730 (core), RFC 5731
// (domain), RFC 5732 (host), RFC 5733 (contact), RFC 5910 (DNSSEC), RFC 3915
// (RGP), RFC 8334 (launch phase) and the IIS 1.2 extension. They are meant for
// marshalling and unmarshalling only; where a type offers Validate, it checks
// the structural rules the schema cannot express in Go (for example DNSSEC
// dsData/keyData exclusivity).
//
// Command types put the XML namespace and the element path in one struct tag,
// e.g. `xml:"urn:ietf:params:xml:ns:domain-1.0 command>check>check"`. The epp
// package turns that namespace into the wire prefix (domain:, contact:, …).
// Optional child elements are pointers so an unset field is omitted entirely;
// encoding/xml never omits a struct value, and the EPP schemas reject empty
// elements such as <domain:ns/>.
//
// Responses are decoded by setting Response.ResultData (and optionally
// Response.Extension) to a pointer of the matching *DataType before
// xml.Unmarshal, or via the generic epp.Decode helper.
//
// Original author: Ahmad Ropai <akhmadrofai@gmail.com>.
package frames
