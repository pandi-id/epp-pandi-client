package epp

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// collapse removes all whitespace between tags so assertions are layout-independent.
func collapse(b []byte) string {
	return regexp.MustCompile(`>\s+<`).ReplaceAllString(string(b), "><")
}

// TestEncodeExtensionsHaveNoValueWrapper guards against the ExtensionBlock
// marshalling bug where extensions were emitted as <extension><Value>…</Value>.
// RFC 5730 Section 2.7.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.7.3
func TestEncodeExtensionsHaveNoValueWrapper(t *testing.T) {
	ds := frames.DNSSEC{KeyTag: 12345, Algorithm: 13, DigestType: 2, Digest: "49FD46E6"}

	create := &frames.DomainCreateType{}
	create.SetDomain("example.id")
	create.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	create.SetRegistrant("reg-1")
	create.AddHostObj("ns1.example.id")
	create.AddDnssec(frames.DNSSECExtensionCreateType{Create: frames.NewDNSSECDataSet(ds)})

	var upd frames.DNSSECExtensionUpdateType
	upd.RemoveDS(ds).AddDS(frames.DNSSEC{KeyTag: 54321, Algorithm: 13, DigestType: 2, Digest: "98765432"})
	update := &frames.DomainUpdateType{}
	update.SetDomain("example.id")
	update.ChangeDnssec(upd)

	check := &frames.DomainCheckType{}
	check.SetMultiDomain([]string{"example.id", "trademark.id"})
	check.SetExtension(frames.LaunchCheckExtensionType{Check: frames.LaunchCheck{Type: "claims", Phase: "claims"}})

	restore := frames.NewDomainRestore("example.id")
	restore.AddExtension(frames.FeeUpdateExtensionType{FeeTransform: frames.NewFeeAck("IDR", 2500000, "Restore Fee")})

	feeCheck := &frames.DomainCheckType{}
	feeCheck.SetMultiDomain([]string{"premium.id"})
	feeCheck.SetExtension(frames.NewFeeCheck("IDR", frames.FeeCommandCreate, &frames.Period{Value: 1, Unit: frames.PeriodUnitYear}))

	feeCreate := &frames.DomainCreateType{}
	feeCreate.SetDomain("premium.id")
	feeCreate.SetRegistrant("reg-1")
	feeCreate.SetExtension(frames.FeeCreateExtensionType{FeeTransform: frames.NewFeeAck("IDR", 5000000, "Registration Fee")})

	sunrise := &frames.DomainCreateType{}
	sunrise.SetDomain("my-trademark.id")
	sunrise.SetRegistrant("reg-1")
	sunrise.SetExtension(frames.NewSunriseCreate("UEQ5NGJXd2dkbVZ5\nYzJsdmJqMGlNUzR3SWo4Kw=="))

	codeMark := &frames.DomainCreateType{}
	codeMark.SetDomain("my-trademark.id")
	codeMark.SetRegistrant("reg-1")
	codeMark.SetExtension(frames.LaunchExtensionCreateSunriseType{Create: frames.LaunchCreateSunrise{
		Phase: frames.LaunchPhase{Name: "sunrise"},
		CodeMarks: []frames.LaunchCodeMark{{
			Code: &frames.LaunchCode{ValidatorID: "sample", Value: "49FD46E6C4B45C55D4AC"},
			Mark: &frames.Mark{Trademarks: []frames.Trademark{{
				ID: "1234-2", MarkName: "Example One", Jurisdiction: "US", RegNum: "234235",
				Holders: []frames.MarkHolder{{Entitlement: frames.MarkHolderOwner, Org: "Example Inc.", Addr: frames.MarkAddr{Street: []string{"123 Example Dr."}, City: "Reston", CC: "US"}}},
				Labels:  []string{"example-one"}, GoodsAndServices: "Services.",
				RegDate: mustTime("2009-08-16T09:00:00Z"),
			}}},
		}},
	}})

	idnCreate := &frames.DomainCreateType{}
	idnCreate.SetDomain("xn--mnchen-3ya.example")
	idnCreate.SetRegistrant("reg-1")
	idnCreate.SetExtension(frames.NewIDNCreate("de", "münchen.example"))

	idnLang := &frames.DomainCreateType{}
	idnLang.SetDomain("xn--mnchen-3ya.example")
	idnLang.SetRegistrant("reg-1")
	idnLang.SetExtension(frames.NewIDNLang("de"))

	launchDelete := &frames.DomainDeleteType{}
	launchDelete.SetDomain("my-trademark.id")
	launchDelete.SetExtension(frames.LaunchDeleteExtensionType{Delete: frames.LaunchApplication{Phase: frames.LaunchPhase{Name: "sunrise"}, ApplicationID: "abc123"}})

	launchInfo := &frames.DomainInfoType{}
	launchInfo.SetDomain("example.id")
	launchInfo.SetExtension(frames.LaunchInfoExtensionType{Info: frames.LaunchInfo{Phase: frames.LaunchPhase{Name: "sunrise"}, ApplicationID: "2393-9323"}})

	tests := []struct {
		name  string
		frame interface{}
		want  []string // substrings that must appear in the collapsed XML
		deny  []string // substrings that must not appear
	}{
		{
			name:  "dnssec create (RFC 5910 §5.2)",
			frame: create,
			want: []string{
				`<extension><secDNS:create xmlns:secDNS="urn:ietf:params:xml:ns:secDNS-1.1"`,
				`<secDNS:dsData><secDNS:keyTag>12345</secDNS:keyTag><secDNS:alg>13</secDNS:alg><secDNS:digestType>2</secDNS:digestType><secDNS:digest>49FD46E6</secDNS:digest></secDNS:dsData>`,
				`<domain:period unit="y">1</domain:period>`,
				`<domain:ns><domain:hostObj>ns1.example.id</domain:hostObj></domain:ns>`,
			},
			deny: []string{"<Value>", "<domain:ns />", "<domain:ns/>"},
		},
		{
			name:  "dnssec update (RFC 5910 §5.3)",
			frame: update,
			want: []string{
				`<extension><secDNS:update xmlns:secDNS="urn:ietf:params:xml:ns:secDNS-1.1"`,
				`<secDNS:rem><secDNS:dsData><secDNS:keyTag>12345</secDNS:keyTag>`,
				`<secDNS:add><secDNS:dsData><secDNS:keyTag>54321</secDNS:keyTag>`,
			},
			deny: []string{"<Value>", "<secDNS:chg", "urgent="},
		},
		{
			name:  "launch claims check (RFC 8334 §3.1)",
			frame: check,
			want: []string{
				`<extension><launch:check xmlns:launch="urn:ietf:params:xml:ns:launch-1.0" type="claims">`,
				`<launch:phase>claims</launch:phase>`,
			},
			deny: []string{"<Value>"},
		},
		{
			name:  "rgp restore request + fee (RFC 3915 §3.1, RFC 8748 §5.2.5)",
			frame: restore,
			want: []string{
				`<extension><rgp:update xmlns:rgp="urn:ietf:params:xml:ns:rgp-1.0"`,
				`<rgp:restore op="request" />`,
				`</rgp:update><fee:update xmlns:fee="urn:ietf:params:xml:ns:epp:fee-1.0"><fee:currency>IDR</fee:currency><fee:fee description="Restore Fee">2500000.00</fee:fee></fee:update></extension>`,
			},
			deny: []string{"<Value>", "<Extensions>"},
		},
		{
			name:  "fee check (RFC 8748 §5.1.1)",
			frame: feeCheck,
			want: []string{
				`<extension><fee:check xmlns:fee="urn:ietf:params:xml:ns:epp:fee-1.0"><fee:currency>IDR</fee:currency><fee:command name="create"><fee:period unit="y">1</fee:period></fee:command></fee:check></extension>`,
			},
			deny: []string{"<Value>"},
		},
		{
			name:  "fee create (RFC 8748 §5.2.1)",
			frame: feeCreate,
			want: []string{
				`<extension><fee:create xmlns:fee="urn:ietf:params:xml:ns:epp:fee-1.0"><fee:currency>IDR</fee:currency><fee:fee description="Registration Fee">5000000.00</fee:fee></fee:create></extension>`,
			},
			deny: []string{"<Value>"},
		},
		{
			name:  "sunrise create with encoded SMD (RFC 8334 §3.3.1, RFC 7848 §2.4)",
			frame: sunrise,
			want: []string{
				`<extension><launch:create xmlns:launch="urn:ietf:params:xml:ns:launch-1.0"><launch:phase>sunrise</launch:phase><smd:encodedSignedMark xmlns:smd="urn:ietf:params:xml:ns:signedMark-1.0" encoding="base64">UEQ5NGJXd2dkbVZ5YzJsdmJqMGlNUzR3SWo4Kw==</smd:encodedSignedMark></launch:create></extension>`,
			},
			deny: []string{"<Value>", "launch:signedMark", "launch:smd"},
		},
		{
			name:  "sunrise create with codeMark + mark (RFC 8334 §2.6.1, RFC 7848 §2.2)",
			frame: codeMark,
			want: []string{
				`<launch:codeMark><launch:code validatorID="sample">49FD46E6C4B45C55D4AC</launch:code><mark:mark xmlns:mark="urn:ietf:params:xml:ns:mark-1.0"><mark:trademark><mark:id>1234-2</mark:id><mark:markName>Example One</mark:markName><mark:holder entitlement="owner"><mark:org>Example Inc.</mark:org><mark:addr><mark:street>123 Example Dr.</mark:street><mark:city>Reston</mark:city><mark:cc>US</mark:cc></mark:addr></mark:holder><mark:jurisdiction>US</mark:jurisdiction><mark:label>example-one</mark:label>`,
				`<mark:regNum>234235</mark:regNum><mark:regDate>2009-08-16T09:00:00Z</mark:regDate></mark:trademark></mark:mark></launch:codeMark>`,
			},
			deny: []string{"<Value>"},
		},
		{
			name:  "idn-1.0 create (draft-ietf-eppext-idnmap)",
			frame: idnCreate,
			want: []string{
				`<extension><idn:data xmlns:idn="urn:ietf:params:xml:ns:idn-1.0"><idn:table>de</idn:table><idn:uname>münchen.example</idn:uname></idn:data></extension>`,
			},
			deny: []string{"<Value>"},
		},
		{
			name:  "idnLang-1.0 create (Verisign)",
			frame: idnLang,
			want: []string{
				`<extension><idnLang:tag xmlns:idnLang="http://www.verisign.com/epp/idnLang-1.0">de</idnLang:tag></extension>`,
			},
			deny: []string{"<Value>"},
		},
		{
			name:  "launch delete (RFC 8334 §3.4)",
			frame: launchDelete,
			want: []string{
				`<delete><domain:delete xmlns:domain="urn:ietf:params:xml:ns:domain-1.0"><domain:name>my-trademark.id</domain:name></domain:delete></delete><extension><launch:delete xmlns:launch="urn:ietf:params:xml:ns:launch-1.0"><launch:phase>sunrise</launch:phase><launch:applicationID>abc123</launch:applicationID></launch:delete></extension>`,
			},
			deny: []string{"<Value>"},
		},
		{
			name:  "launch info (RFC 8334 §3.2)",
			frame: launchInfo,
			want: []string{
				`<extension><launch:info xmlns:launch="urn:ietf:params:xml:ns:launch-1.0"><launch:phase>sunrise</launch:phase><launch:applicationID>2393-9323</launch:applicationID></launch:info></extension>`,
			},
			deny: []string{"<Value>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := Encode(tt.frame, ClientXMLAttributes())
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			got := collapse(out)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in:\n%s", w, out)
				}
			}
			for _, d := range tt.deny {
				if strings.Contains(got, d) {
					t.Errorf("unexpected %q in:\n%s", d, out)
				}
			}
		})
	}
}

// TestEncodeOmitsUnsetOptionalStructs verifies that unset optional elements are
// not emitted as empty tags, which the EPP schemas reject.
func TestEncodeOmitsUnsetOptionalStructs(t *testing.T) {
	create := &frames.DomainCreateType{}
	create.SetDomain("minimal.id")
	create.SetRegistrant("reg-1")

	contact := &frames.ContactCreateType{}
	contact.SetContactID("c-1")
	contact.SetEmail("a@b.id")

	transfer := &frames.DomainTransferTypeCommand{}
	transfer.SetDomain("x.id")
	transfer.SetOperation(frames.TransferOpQuery)

	for name, frame := range map[string]interface{}{"domain create": create, "contact create": contact, "domain transfer": transfer} {
		out, err := Encode(frame, ClientXMLAttributes())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := collapse(out)
		for _, bad := range []string{"<domain:period", "<domain:ns", "<contact:voice", "<contact:fax", "<domain:authInfo", "<contact:authInfo"} {
			if strings.Contains(got, bad) {
				t.Errorf("%s: unexpected %q in:\n%s", name, bad, out)
			}
		}
	}
}

// TestEncodeUnknownNamespace verifies Encode returns an error instead of panicking.
func TestEncodeUnknownNamespace(t *testing.T) {
	type bogus struct {
		X string `xml:"urn:example:unregistered-1.0 command>create>create"`
	}
	_, err := Encode(bogus{X: "x"}, ClientXMLAttributes())
	if !errors.Is(err, ErrUnknownNamespace) {
		t.Fatalf("expected ErrUnknownNamespace, got %v", err)
	}
}

func mustTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

// TestSunriseValidate covers the RFC 8334 §3.3.1 exclusivity rule and that
// sendCommand-level validation sees it through the ExtensionBlock.
func TestSunriseValidate(t *testing.T) {
	var both frames.LaunchExtensionCreateSunriseType
	both.Create.Phase = frames.LaunchPhase{Name: "sunrise"}
	both.Create.EncodedSignedMark = frames.NewEncodedSignedMark("AA==")
	both.Create.CodeMarks = []frames.LaunchCodeMark{{Code: &frames.LaunchCode{Value: "x"}}}
	if err := both.Validate(); err == nil {
		t.Error("codeMark + encodedSignedMark should be invalid")
	}
	var none frames.LaunchExtensionCreateSunriseType
	none.Create.Phase = frames.LaunchPhase{Name: "sunrise"}
	if err := none.Validate(); err == nil {
		t.Error("sunrise without validation data should be invalid")
	}
	create := &frames.DomainCreateType{}
	create.SetDomain("x.id")
	create.SetExtension(none)
	if err := create.Validate(); err == nil {
		t.Error("DomainCreateType.Validate should propagate the extension error")
	}
}

// TestDecodeLaunchClaimsCheck decodes the repo's claims check response template.
func TestDecodeLaunchClaimsCheck(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "xml", "response", "extensions", "launch-check-claims.xml"))
	if err != nil {
		t.Fatal(err)
	}
	ext := &frames.LaunchCheckDataType{}
	if _, _, err := Decode[frames.DomainCheckDataType](raw, ext); err != nil {
		t.Fatal(err)
	}
	if len(ext.CheckData.CD) != 3 {
		t.Fatalf("want 3 launch:cd, got %d", len(ext.CheckData.CD))
	}
	first := ext.CheckData.CD[0]
	if !first.Name.Exists || first.ClaimKeys[0].ValidatorID != "tmch" || !strings.Contains(first.ClaimKey(), "2013041500/2/6/9/") {
		t.Errorf("claim key not decoded: %+v", first)
	}
	if ext.CheckData.CD[2].Name.Exists || ext.CheckData.CD[2].ClaimKey() != "" {
		t.Errorf("third cd should have no claim: %+v", ext.CheckData.CD[2])
	}
}

// TestFeeNamespaceSwitch verifies FeeNamespace selects the draft namespace.
func TestFeeNamespaceSwitch(t *testing.T) {
	old := frames.FeeNamespace
	frames.FeeNamespace = frames.NameSpaceFee021
	defer func() { frames.FeeNamespace = old }()

	c := &frames.DomainCheckType{}
	c.SetMultiDomain([]string{"x.id"})
	c.SetExtension(frames.NewFeeCheck("IDR", frames.FeeCommandCreate, nil))
	out, err := Encode(c, ClientXMLAttributes())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(collapse(out), `<fee:check xmlns:fee="urn:ietf:params:xml:ns:epp:fee-0.21">`) {
		t.Fatalf("expected fee-0.21 namespace in:\n%s", out)
	}
}

// TestDecodeFeeCheckResponse decodes the repo's fee-0.21 check template and a
// fee-1.0 shaped payload with the same response types.
func TestDecodeFeeCheckResponse(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "xml", "response", "extensions", "fee-check-domain.xml"))
	if err != nil {
		t.Fatal(err)
	}
	ext := &frames.FeeCheckDataType{}
	resp, data, err := Decode[frames.DomainCheckDataType](raw, ext)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Code() != frames.CodeSuccess || len(data.CheckData.CheckDomain) != 3 {
		t.Fatalf("unexpected resData: code=%d cds=%d", resp.Code(), len(data.CheckData.CheckDomain))
	}
	if len(ext.CheckData.CD) != 3 {
		t.Fatalf("want 3 fee:cd, got %d", len(ext.CheckData.CD))
	}
	premium := ext.CheckData.CD[0]
	if premium.ObjectID != "premium.id" || ext.CheckData.Currency != "IDR" || len(premium.Commands) != 4 {
		t.Fatalf("unexpected premium cd: %+v (currency %q)", premium, ext.CheckData.Currency)
	}
	if premium.Commands[0].Name != frames.FeeCommandCreate || premium.Class != "premium" {
		t.Fatalf("unexpected create quote: %+v class=%q", premium.Commands[0], premium.Class)
	}
	if total, _ := premium.Commands[0].Total(); total != 5000000 {
		t.Fatalf("total = %v, want 5000000", total)
	}
	if premium.Commands[0].Fees[0].GracePeriod != "P5D" || premium.Commands[0].Fees[0].Refundable == nil || !*premium.Commands[0].Fees[0].Refundable {
		t.Fatalf("fee attributes not decoded: %+v", premium.Commands[0].Fees[0])
	}
	if ext.CheckData.CD[2].Reason == "" {
		t.Fatal("expected reason on unavailable name")
	}

	// fee-1.0 shape: currency once at chkData level, avail attr on cd.
	raw10 := []byte(`<?xml version="1.0"?><epp xmlns="urn:ietf:params:xml:ns:epp-1.0"><response><result code="1000"><msg>OK</msg></result><extension><fee:chkData xmlns:fee="urn:ietf:params:xml:ns:epp:fee-1.0"><fee:currency>USD</fee:currency><fee:cd avail="1"><fee:objID>a.id</fee:objID><fee:command name="create"><fee:period unit="y">1</fee:period><fee:fee>10.00</fee:fee></fee:command></fee:cd></fee:chkData></extension><trID><svTRID>1</svTRID></trID></response></epp>`)
	ext10 := &frames.FeeCheckDataType{}
	if _, _, err := Decode[frames.DomainCheckDataType](raw10, ext10); err != nil {
		t.Fatal(err)
	}
	if ext10.CheckData.Currency != "USD" || ext10.CheckData.CD[0].Available == nil || !*ext10.CheckData.CD[0].Available {
		t.Fatalf("fee-1.0 decode failed: %+v", ext10.CheckData)
	}
}

// TestDNSSECValidate covers the RFC 5910 mutual-exclusion rules.
func TestDNSSECValidate(t *testing.T) {
	ds := frames.DNSSEC{KeyTag: 1, Algorithm: 13, DigestType: 2, Digest: "AB"}
	key := frames.DNSSECKeyData{Flags: 257, Protocol: 3, Algorithm: 13, PublicKey: "AQ=="}

	if err := frames.NewDNSSECDataSet(ds).Validate(); err != nil {
		t.Errorf("dsData only should be valid: %v", err)
	}
	if err := (frames.DNSSECOrKeyData{DNSSECData: []frames.DNSSEC{ds}, KeyData: []frames.DNSSECKeyData{key}}).Validate(); err == nil {
		t.Error("dsData + keyData should be invalid")
	}
	if err := (frames.DNSSECOrKeyData{}).Validate(); err == nil {
		t.Error("empty dsOrKey should be invalid")
	}
	if err := (frames.DNSSECRemove{All: &frames.DNSSECRemoveAll{Value: true}, DNSSECdata: []frames.DNSSEC{ds}}).Validate(); err == nil {
		t.Error("rem all + dsData should be invalid")
	}
	if err := (frames.DNSSECRemove{}).Validate(); err == nil {
		t.Error("empty rem should be invalid")
	}
	if err := (frames.DNSSECExtensionUpdate{}).Validate(); err == nil {
		t.Error("update with no blocks should be invalid")
	}
	var ok frames.DNSSECExtensionUpdateType
	ok.RemoveAll().AddDS(ds)
	if err := ok.Validate(); err != nil {
		t.Errorf("remove all + add should be valid: %v", err)
	}
}

// TestEncodeContactDisclose pins the RFC 5733 §2.9 disclose shape: empty
// children, typed name/org/addr, flag attribute.
func TestEncodeContactDisclose(t *testing.T) {
	c := &frames.ContactCreateType{}
	c.SetContactID("c-1")
	c.SetEmail("a@b.id")
	c.AddPostalInfo(frames.PostalInfo{Type: frames.PostalInfoInternational, Name: "A", Address: frames.Address{City: "X", CountryCode: "ID"}})
	c.SetAuthInfo("c0ntactP@ss")
	c.SetDisclose(frames.NewDisclose(false).WithName(frames.PostalInfoInternational).WithVoice().WithEmail())

	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	out, err := Encode(c, ClientXMLAttributes())
	if err != nil {
		t.Fatal(err)
	}
	got := collapse(out)
	want := `<contact:disclose flag="false"><contact:name type="int" /><contact:voice /><contact:email /></contact:disclose>`
	if !strings.Contains(got, want) {
		t.Fatalf("missing %q in:\n%s", want, out)
	}

	empty := frames.NewDisclose(true)
	c.SetDisclose(empty)
	if err := c.Validate(); err == nil {
		t.Error("disclose with no elements should be invalid")
	}
}

// TestEncodeRenewCurExpDateIsXSDate pins RFC 5731 §3.2.3: <curExpDate> is an
// xs:date, never a timestamp.
func TestEncodeRenewCurExpDateIsXSDate(t *testing.T) {
	r := &frames.DomainRenewType{}
	r.SetDomain("example.id")
	r.SetExpDate(time.Date(2026, 1, 15, 17, 30, 0, 0, time.FixedZone("WIB", 7*3600)))
	r.SetPeriod(frames.Period{Value: 1, Unit: frames.PeriodUnitYear})
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	out, err := Encode(r, ClientXMLAttributes())
	if err != nil {
		t.Fatal(err)
	}
	got := collapse(out)
	if !strings.Contains(got, `<domain:curExpDate>2026-01-15</domain:curExpDate>`) {
		t.Fatalf("curExpDate must be YYYY-MM-DD, got:\n%s", out)
	}

	var fromString frames.DomainRenewType
	if err := fromString.SetCurExpDate("2027-03-31"); err != nil {
		t.Fatal(err)
	}
	if fromString.Renew.ExpireDate.String() != "2027-03-31" {
		t.Errorf("SetCurExpDate: %s", fromString.Renew.ExpireDate)
	}
	if _, err := frames.ParseDate("2027-03-31T08:00:00.0Z"); err != nil {
		t.Errorf("timestamps should be accepted on input: %v", err)
	}
	if _, err := frames.ParseDate("31/03/2027"); err == nil {
		t.Error("non-ISO date should be rejected")
	}
	if err := (&frames.DomainRenewType{Renew: frames.DomainRenew{Name: "x.id"}}).Validate(); err == nil {
		t.Error("missing curExpDate should fail validation")
	}
}

// TestEncodeLoginAndHostUpdateShapes pins two schema rules: <svcExtension> is
// omitted when there are no extURIs (epp-1.0.xsd requires extURI+ inside it),
// and <host:chg> is omitted unless a rename is requested.
func TestEncodeLoginAndHostUpdateShapes(t *testing.T) {
	login := frames.NewLogin("registrar", "s3cret!", []string{frames.NameSpaceDomain}, nil)
	if err := login.Validate(); err != nil {
		t.Fatal(err)
	}
	out, err := Encode(login, ClientXMLAttributes())
	if err != nil {
		t.Fatal(err)
	}
	got := collapse(out)
	if strings.Contains(got, "svcExtension") {
		t.Fatalf("svcExtension must be omitted without extURIs:\n%s", out)
	}
	if !strings.Contains(got, `<login><clID>registrar</clID><pw>s3cret!</pw><options><version>1.0</version><lang>en</lang></options><svcs><objURI>urn:ietf:params:xml:ns:domain-1.0</objURI></svcs></login>`) {
		t.Fatalf("unexpected login shape:\n%s", out)
	}
	login.SetExtensionURIs([]string{frames.NameSpaceDNSSEC11})
	out, _ = Encode(login, ClientXMLAttributes())
	if !strings.Contains(collapse(out), `<svcExtension><extURI>urn:ietf:params:xml:ns:secDNS-1.1</extURI></svcExtension>`) {
		t.Fatalf("svcExtension missing:\n%s", out)
	}
	if err := frames.NewLogin("ab", "s3cret!", []string{frames.NameSpaceDomain}, nil).Validate(); err == nil {
		t.Error("2-char clID should fail")
	}
	if err := frames.NewLogin("registrar", "short", []string{frames.NameSpaceDomain}, nil).Validate(); err == nil {
		t.Error("5-char pw should fail")
	}

	h := &frames.HostUpdateType{}
	h.SetHost("ns1.example.id")
	h.AddStatus(frames.HostStatus{HostStatusType: frames.HostStatusClientUpdateProhibited})
	if err := h.Validate(); err != nil {
		t.Fatal(err)
	}
	out, _ = Encode(h, ClientXMLAttributes())
	if strings.Contains(collapse(out), "<host:chg") {
		t.Fatalf("host:chg must be omitted without a rename:\n%s", out)
	}
	h.ChangeHost("ns2.example.id")
	out, _ = Encode(h, ClientXMLAttributes())
	if !strings.Contains(collapse(out), `<host:chg><host:name>ns2.example.id</host:name></host:chg>`) {
		t.Fatalf("host:chg missing:\n%s", out)
	}
	if err := (&frames.HostUpdateType{Update: frames.HostUpdate{Name: "x"}}).Validate(); err == nil {
		t.Error("host update with no add/rem/chg should fail")
	}
}

// TestCreateRequiresAuthInfo pins the XSD createType rule for domain and contact.
func TestCreateRequiresAuthInfo(t *testing.T) {
	d := &frames.DomainCreateType{}
	d.SetDomain("x.id")
	d.SetRegistrant("r")
	if err := d.Validate(); err == nil {
		t.Error("domain create without authInfo should fail")
	}
	d.SetAuthInfo("s3cur3P@ss")
	if err := d.Validate(); err != nil {
		t.Errorf("domain create with authInfo: %v", err)
	}

	c := &frames.ContactCreateType{}
	c.SetContactID("c1")
	c.SetEmail("a@b.id")
	c.AddPostalInfo(frames.PostalInfo{Type: frames.PostalInfoInternational, Name: "A", Address: frames.Address{City: "X", CountryCode: "ID"}})
	if err := c.Validate(); err == nil {
		t.Error("contact create without authInfo should fail")
	}
	c.SetAuthInfo("c0ntactP@ss")
	if err := c.Validate(); err != nil {
		t.Errorf("contact create with authInfo: %v", err)
	}
}

// TestNullAuthInfoAndPanData covers <domain:null/> in an update and decoding
// a pending-action notification from the poll queue.
func TestNullAuthInfoAndPanData(t *testing.T) {
	u := &frames.DomainUpdateType{}
	u.SetDomain("x.id")
	u.ChangeData(frames.DomainChange{AuthInfo: frames.NullAuthInfo()})
	out, err := Encode(u, ClientXMLAttributes())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(collapse(out), `<domain:chg><domain:authInfo><domain:null /></domain:authInfo></domain:chg>`) {
		t.Fatalf("null authInfo not encoded:\n%s", out)
	}

	raw := []byte(`<?xml version="1.0"?><epp xmlns="urn:ietf:params:xml:ns:epp-1.0"><response><result code="1301"><msg>ack to dequeue</msg></result><msgQ count="1" id="77"><qDate>2026-05-25T07:00:00.0Z</qDate><msg>Pending action completed</msg></msgQ><resData><domain:panData xmlns:domain="urn:ietf:params:xml:ns:domain-1.0"><domain:name paResult="1">example.id</domain:name><domain:paTRID><clTRID>EPP-1</clTRID><svTRID>SV-9</svTRID></domain:paTRID><domain:paDate>2026-05-25T07:00:00.0Z</domain:paDate></domain:panData></resData><trID><svTRID>SV-10</svTRID></trID></response></epp>`)
	resp, pan, err := Decode[frames.DomainPanDataType](raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Code() != frames.CodeSuccessAckToDequeue || resp.MessageQ == nil || resp.MessageQ.ID != "77" {
		t.Fatalf("msgQ not decoded: %+v", resp.MessageQ)
	}
	if !pan.PanData.Name.PendingActivationResult || pan.PanData.Name.Name != "example.id" || pan.PanData.PaTRID.ServerTransactionID != "SV-9" {
		t.Fatalf("panData not decoded: %+v", pan.PanData)
	}
}
