package frames

import (
	"encoding/base64"
	"testing"
	"time"
)

// sampleSignedMark mirrors the structure of RFC 7848 Section 2.3's example
// (signature body abbreviated; it is carried verbatim, not verified).
const sampleSignedMark = `<?xml version="1.0" encoding="UTF-8"?>
<smd:signedMark xmlns:smd="urn:ietf:params:xml:ns:signedMark-1.0" id="1-2">
  <smd:issuerInfo issuerID="2">
    <smd:org>Example Inc.</smd:org>
    <smd:email>support@example.tld</smd:email>
    <smd:url>http://www.example.tld</smd:url>
    <smd:voice x="1234">+1.7035555555</smd:voice>
  </smd:issuerInfo>
  <smd:notBefore>2009-08-16T09:00:00.0Z</smd:notBefore>
  <smd:notAfter>2010-08-16T09:00:00.0Z</smd:notAfter>
  <mark:mark xmlns:mark="urn:ietf:params:xml:ns:mark-1.0">
    <mark:trademark>
      <mark:id>1234-2</mark:id>
      <mark:markName>Example One</mark:markName>
      <mark:holder entitlement="owner">
        <mark:org>Example Inc.</mark:org>
        <mark:addr>
          <mark:street>123 Example Dr.</mark:street>
          <mark:street>Suite 100</mark:street>
          <mark:city>Reston</mark:city>
          <mark:sp>VA</mark:sp>
          <mark:pc>20190</mark:pc>
          <mark:cc>US</mark:cc>
        </mark:addr>
      </mark:holder>
      <mark:jurisdiction>US</mark:jurisdiction>
      <mark:class>35</mark:class>
      <mark:class>36</mark:class>
      <mark:label>example-one</mark:label>
      <mark:label>exampleone</mark:label>
      <mark:goodsAndServices>Dirigendas et eiusmodi featuring infringo in airfare et cartam servicia.</mark:goodsAndServices>
      <mark:regNum>234235</mark:regNum>
      <mark:regDate>2009-08-16T09:00:00.0Z</mark:regDate>
      <mark:exDate>2015-08-16T09:00:00.0Z</mark:exDate>
    </mark:trademark>
  </mark:mark>
  <Signature xmlns="http://www.w3.org/2000/09/xmldsig#">
    <SignedInfo><CanonicalizationMethod Algorithm="http://www.w3.org/2001/10/xml-exc-c14n#"/></SignedInfo>
    <SignatureValue>abc==</SignatureValue>
  </Signature>
</smd:signedMark>`

func TestParseSMDFile(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString([]byte(sampleSignedMark))
	// Wrap at 64 columns like real .smd files.
	var wrapped string
	for i := 0; i < len(b64); i += 64 {
		end := i + 64
		if end > len(b64) {
			end = len(b64)
		}
		wrapped += b64[i:end] + "\n"
	}
	file := "Marks: Example One\nsmdID: 1-2\nU-labels: example-one\nValidation: 2009-08-16T09:00:00.0Z\n" +
		"-----BEGIN ENCODED SMD-----\n" + wrapped + "-----END ENCODED SMD-----\n"

	smd, err := ParseSMD([]byte(file))
	if err != nil {
		t.Fatal(err)
	}
	if smd.Header["smdID"] != "1-2" || smd.Header["Marks"] != "Example One" {
		t.Errorf("header not parsed: %v", smd.Header)
	}
	if smd.Encoded != b64 {
		t.Error("encoded payload should be the base64 without line breaks")
	}
	sm := smd.SignedMark
	if sm.ID != "1-2" || sm.IssuerInfo.IssuerID != "2" || sm.IssuerInfo.Org != "Example Inc." {
		t.Errorf("issuer not decoded: %+v", sm.IssuerInfo)
	}
	if len(sm.Mark.Trademarks) != 1 {
		t.Fatalf("want 1 trademark, got %d", len(sm.Mark.Trademarks))
	}
	tm := sm.Mark.Trademarks[0]
	if tm.MarkName != "Example One" || tm.RegNum != "234235" || len(tm.Classes) != 2 || tm.Holders[0].Addr.CC != "US" {
		t.Errorf("trademark not decoded: %+v", tm)
	}
	if !sm.Covers("Example-One") || sm.Covers("other") {
		t.Error("Covers mismatch")
	}
	if err := sm.ValidAt(time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Errorf("should be valid in window: %v", err)
	}
	if err := sm.ValidAt(time.Date(2011, 1, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("should be expired")
	}
	if sm.Signature == nil || sm.Signature.InnerXML == "" {
		t.Error("signature should be retained verbatim")
	}

	// Bare base64 and raw XML inputs are accepted too.
	if s, err := ParseSMD([]byte(b64)); err != nil || s.SignedMark.ID != "1-2" {
		t.Errorf("bare base64: %v", err)
	}
	if s, err := ParseSMD([]byte(sampleSignedMark)); err != nil || s.SignedMark.ID != "1-2" {
		t.Errorf("raw xml: %v", err)
	}
	if _, err := ParseSMD([]byte("not base64!")); err == nil {
		t.Error("garbage should fail")
	}
}
