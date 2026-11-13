package epp

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/al0fayz/epp-pandi-client/frames"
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

	restore := &frames.DomainRestoreType{}
	restore.SetDomain("example.id")
	restore.Extension = &frames.RgpUpdateType{Rgp: frames.RgpType{Restore: frames.Restore{Op: frames.RestoreOpRequest}}}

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
				`<extension><launch:check type="claims" xmlns:launch="urn:ietf:params:xml:ns:launch-1.0"`,
				`<launch:phase>claims</launch:phase>`,
			},
			deny: []string{"<Value>"},
		},
		{
			name:  "rgp restore request (RFC 3915 §3.1)",
			frame: restore,
			want: []string{
				`<extension><rgp:update xmlns:rgp="urn:ietf:params:xml:ns:rgp-1.0"`,
				`<rgp:restore op="request" />`,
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
	contact.SetContactId("c-1")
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
