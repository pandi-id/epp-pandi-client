package epp

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pandi-id/epp-pandi-client/v2/frames"
)

// xsdValidate runs xmllint against the IANA schemas vendored in
// test/testdata/xsd. The test is skipped when xmllint is not installed, so CI
// without libxml2 still passes; run it locally before a release.
func xsdValidate(t *testing.T, name string, doc []byte) {
	t.Helper()
	xmllint, err := exec.LookPath("xmllint")
	if err != nil {
		t.Skip("xmllint not installed")
	}
	schema := filepath.Join("..", "test", "testdata", "xsd", "all.xsd")
	if _, err := os.Stat(schema); err != nil {
		t.Skip("schemas not present")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, name+".xml")
	if err := os.WriteFile(path, doc, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(xmllint, "--noout", "--nonet", "--schema", schema, path).CombinedOutput()
	if err != nil {
		t.Errorf("%s does not validate against the IANA schemas:\n%s\n%s", name, out, doc)
	}
}

func encodeFor(t *testing.T, frame interface{}) []byte {
	t.Helper()
	out, err := EncodeWithTxnID(frame, ClientXMLAttributes(), "ABC-12345")
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return out
}

// TestFramesValidateAgainstXSD encodes one instance of every command and
// extension this library can send and validates each against the official
// XSDs (RFC 5730–5733, 5910, 3915, 8334, 7848, 8748).
func TestFramesValidateAgainstXSD(t *testing.T) {
	ds := frames.DNSSEC{KeyTag: 12345, Algorithm: 13, DigestType: 2, Digest: "49FD46E6C4B45C55D4AC69CBD3CD34AC1AFF6B7BC6B7C7CC9D8E1A1B2C3D4E5F6A"}
	period := frames.Period{Value: 1, Unit: frames.PeriodUnitYear}
	postal := frames.PostalInfo{Type: frames.PostalInfoInternational, Name: "Budi Santoso", Organization: "PT Contoh",
		Address: frames.Address{Street: []string{"Jl. Contoh 1"}, City: "Jakarta", StateProvince: "DKI", PostalCode: "12345", CountryCode: "ID"}}

	frameOf := map[string]func() interface{}{
		"login": func() interface{} {
			return frames.NewLogin("registrar-001", "s3cr3tP@ss", DefaultObjectURIs, DefaultExtensionURIs[:3])
		},
		"login-no-ext": func() interface{} {
			return frames.NewLogin("registrar-001", "s3cr3tP@ss", DefaultObjectURIs, nil)
		},
		"logout": func() interface{} { return frames.Logout{} },
		"hello":  func() interface{} { return frames.Hello{} },
		"poll-req": func() interface{} {
			return &frames.Poll{Poll: frames.PollCommand{Operation: frames.PollOperationRequest}}
		},
		"poll-ack": func() interface{} {
			id := "12345"
			return &frames.Poll{Poll: frames.PollCommand{Operation: frames.PollOperationAcknowledge, MessageID: &id}}
		},
		"domain-check": func() interface{} {
			c := &frames.DomainCheckType{}
			c.SetMultiDomain([]string{"example.id", "contoh.id"})
			return c
		},
		"domain-info": func() interface{} {
			i := &frames.DomainInfoType{}
			i.SetDomain("example.id")
			i.SetAuthInfo("s3cr3tP@ss")
			return i
		},
		"domain-create": func() interface{} {
			c := &frames.DomainCreateType{}
			c.SetDomain("example.id")
			c.SetPeriod(period)
			c.SetRegistrant("registrant-001")
			c.AddContact(frames.Contact{Name: "admin-001", Type: frames.ContactTypeAdmin})
			c.AddContact(frames.Contact{Name: "tech-001", Type: frames.ContactTypeTech})
			c.AddContact(frames.Contact{Name: "billing-001", Type: frames.ContactTypeBilling})
			c.AddHostObj("ns1.example.id")
			c.AddHostObj("ns2.example.id")
			c.SetAuthInfo("s3cr3tP@ss")
			return c
		},
		"domain-create-hostattr": func() interface{} {
			c := &frames.DomainCreateType{}
			c.SetDomain("example.id")
			c.SetRegistrant("registrant-001")
			c.AddHostAttr(frames.HostAttribute{HostName: "ns1.example.id", HostAddress: []frames.HostAddress{{Address: "192.0.2.1", IP: frames.HostIPv4}, {Address: "2001:db8::1", IP: frames.HostIPv6}}})
			c.AddHostAttr(frames.HostAttribute{HostName: "ns2.example.net"})
			c.SetAuthInfo("s3cr3tP@ss")
			return c
		},
		"domain-create-dnssec": func() interface{} {
			c := &frames.DomainCreateType{}
			c.SetDomain("example.id")
			c.SetRegistrant("registrant-001")
			c.SetAuthInfo("s3cr3tP@ss")
			c.AddDnssec(frames.DNSSECExtensionCreateType{Create: frames.NewDNSSECDataSet(ds)})
			return c
		},
		"domain-create-keydata": func() interface{} {
			c := &frames.DomainCreateType{}
			c.SetDomain("example.id")
			c.SetRegistrant("registrant-001")
			c.SetAuthInfo("s3cr3tP@ss")
			c.AddDnssec(frames.DNSSECExtensionCreateType{Create: frames.NewKeyDataSet(frames.DNSSECKeyData{Flags: 257, Protocol: 3, Algorithm: 13, PublicKey: "AwEAAQ=="})})
			return c
		},
		"domain-update": func() interface{} {
			u := &frames.DomainUpdateType{}
			u.SetDomain("example.id")
			u.AddData(frames.DomainAddRemove{NameServer: &frames.NameServer{HostObject: []string{"ns3.example.id"}},
				Contact: []frames.Contact{{Name: "admin-002", Type: frames.ContactTypeAdmin}},
				Status:  []frames.DomainStatus{{DomainStatusType: frames.DomainStatusClientHold, Language: "en", Status: "payment overdue"}}})
			u.RemoveData(frames.DomainAddRemove{NameServer: &frames.NameServer{HostObject: []string{"ns1.example.id"}}})
			u.ChangeData(frames.DomainChange{Registrant: "registrant-002", AuthInfo: &frames.AuthInfo{Password: "n3wP@ss"}})
			return u
		},
		"domain-update-null-authinfo": func() interface{} {
			u := &frames.DomainUpdateType{}
			u.SetDomain("example.id")
			u.ChangeData(frames.DomainChange{AuthInfo: frames.NullAuthInfo()})
			return u
		},
		"domain-update-dnssec": func() interface{} {
			u := &frames.DomainUpdateType{}
			u.SetDomain("example.id")
			var ext frames.DNSSECExtensionUpdateType
			ext.RemoveAll().AddDS(ds).SetMaxSigLife(604800)
			ext.Update.Urgent = true
			u.ChangeDnssec(ext)
			return u
		},
		"domain-renew": func() interface{} {
			r := &frames.DomainRenewType{}
			r.SetDomain("example.id")
			r.SetExpDate(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
			r.SetPeriod(period)
			return r
		},
		"domain-delete": func() interface{} {
			d := &frames.DomainDeleteType{}
			d.SetDomain("example.id")
			return d
		},
		"domain-transfer": func() interface{} {
			tr := &frames.DomainTransferTypeCommand{}
			tr.SetDomain("example.id")
			tr.SetOperation(frames.TransferOpRequest)
			tr.SetPeriod(period)
			tr.SetAuthInfo("s3cr3tP@ss")
			return tr
		},
		"domain-restore-request": func() interface{} { return frames.NewDomainRestore("example.id") },
		"domain-restore-report": func() interface{} {
			r := &frames.DomainRestoreReportType{}
			r.SetDomain("example.id")
			r.SetReport(frames.RgpRestoreReport{PreData: "pre", PostData: "post", DeleteTime: "2026-04-01T10:00:00.0Z",
				RestoreTime: "2026-04-05T10:00:00.0Z", RestoreReason: "mistake", Statements: []string{"s1", "s2"}, Other: "n/a"})
			return r
		},
		"domain-restore-with-fee": func() interface{} {
			r := frames.NewDomainRestore("example.id")
			r.AddExtension(frames.FeeUpdateExtensionType{FeeTransform: frames.NewFeeAck("IDR", 2500000, "Restore Fee")})
			return r
		},
		"domain-check-launch-claims": func() interface{} {
			c := &frames.DomainCheckType{}
			c.SetMultiDomain([]string{"example.id"})
			c.SetExtension(frames.LaunchCheckExtensionType{Check: frames.LaunchCheck{Type: "claims", Phase: "claims"}})
			return c
		},
		"domain-check-fee": func() interface{} {
			c := &frames.DomainCheckType{}
			c.SetMultiDomain([]string{"example.id"})
			c.SetExtension(frames.NewFeeCheck("IDR", frames.FeeCommandCreate, &period))
			return c
		},
		"domain-create-fee": func() interface{} {
			c := &frames.DomainCreateType{}
			c.SetDomain("example.id")
			c.SetRegistrant("registrant-001")
			c.SetAuthInfo("s3cr3tP@ss")
			c.SetExtension(frames.FeeCreateExtensionType{FeeTransform: frames.NewFeeAck("IDR", 5000000, "Registration Fee")})
			return c
		},
		"domain-create-sunrise-smd": func() interface{} {
			c := &frames.DomainCreateType{}
			c.SetDomain("example.id")
			c.SetRegistrant("registrant-001")
			c.SetAuthInfo("s3cr3tP@ss")
			c.SetExtension(frames.NewSunriseCreate("UEQ5NGJXd2dkbVZ5YzJsdmJqMGlNUzR3SWo4Kw=="))
			return c
		},
		"domain-create-sunrise-codemark": func() interface{} {
			c := &frames.DomainCreateType{}
			c.SetDomain("example.id")
			c.SetRegistrant("registrant-001")
			c.SetAuthInfo("s3cr3tP@ss")
			c.SetExtension(frames.LaunchExtensionCreateSunriseType{Create: frames.LaunchCreateSunrise{
				Phase: frames.LaunchPhase{Name: "sunrise"},
				CodeMarks: []frames.LaunchCodeMark{{
					Code: &frames.LaunchCode{ValidatorID: "sample", Value: "49FD46E6C4B45C55D4AC"},
					Mark: &frames.Mark{Trademarks: []frames.Trademark{{
						ID: "1234-2", MarkName: "Example One", Jurisdiction: "US", RegNum: "234235",
						Holders: []frames.MarkHolder{{Entitlement: frames.MarkHolderOwner, Org: "Example Inc.", Addr: frames.MarkAddr{Street: []string{"123 Example Dr."}, City: "Reston", SP: "VA", PC: "20190", CC: "US"}}},
						Classes: []int{35}, Labels: []string{"example-one"}, GoodsAndServices: "Services.",
						RegDate: time.Date(2009, 8, 16, 9, 0, 0, 0, time.UTC),
					}}},
				}},
			}})
			return c
		},
		"domain-create-claims": func() interface{} {
			c := &frames.DomainCreateType{}
			c.SetDomain("example.id")
			c.SetRegistrant("registrant-001")
			c.SetAuthInfo("s3cr3tP@ss")
			c.SetExtension(frames.LaunchExtensionCreateClaimsType{Create: frames.LaunchCreateClaims{
				Phase:   frames.LaunchPhase{Name: "claims"},
				Notices: []frames.LaunchNotice{frames.NewLaunchNotice("49FD46E6C4B45C55D4AC", "2026-06-01T09:00:00.0Z", "2026-05-13T08:00:00.0Z")},
			}})
			return c
		},
		"domain-info-launch": func() interface{} {
			i := &frames.DomainInfoType{}
			i.SetDomain("example.id")
			i.SetExtension(frames.LaunchInfoExtensionType{Info: frames.LaunchInfo{Phase: frames.LaunchPhase{Name: "sunrise"}, ApplicationID: "2393-9323"}})
			return i
		},
		"domain-delete-launch": func() interface{} {
			d := &frames.DomainDeleteType{}
			d.SetDomain("example.id")
			d.SetExtension(frames.LaunchDeleteExtensionType{Delete: frames.LaunchApplication{Phase: frames.LaunchPhase{Name: "sunrise"}, ApplicationID: "2393-9323"}})
			return d
		},
		"contact-check": func() interface{} {
			c := &frames.ContactCheckType{}
			c.SetMultiContact([]string{"contact-001", "contact-002"})
			return c
		},
		"contact-info": func() interface{} {
			i := &frames.ContactInfoType{}
			i.SetContact("contact-001")
			i.SetAuthInfo("c0ntactP@ss")
			return i
		},
		"contact-create": func() interface{} {
			c := &frames.ContactCreateType{}
			c.SetContactID("contact-001")
			c.AddPostalInfo(postal)
			c.AddVoice(frames.E164Type{Value: "+62.2112345678", X: "12"})
			c.AddFax(frames.E164Type{Value: "+62.2112345679"})
			c.SetEmail("budi@example.id")
			c.SetAuthInfo("c0ntactP@ss")
			c.SetDisclose(frames.NewDisclose(false).WithVoice().WithEmail())
			return c
		},
		"contact-update": func() interface{} {
			u := &frames.ContactUpdateType{}
			u.SetContactID("contact-001")
			u.AddStatus(frames.ContactStatus{ContactStatusType: frames.ContactStatusClientUpdateProhibited})
			u.ChangePostalInfo(postal)
			u.ChangeVoice(frames.E164Type{Value: "+62.2187654321"})
			u.ChangeEmail("new@example.id")
			u.ChangeAuthInfo("n3wC0ntactP@ss")
			u.ChangeDisclose(frames.NewDisclose(true).WithName(frames.PostalInfoInternational))
			return u
		},
		"contact-delete": func() interface{} {
			d := &frames.ContactDeleteType{}
			d.SetContactID("contact-001")
			return d
		},
		"contact-transfer": func() interface{} {
			return frames.NewContactTransfer(frames.TransferOpRequest, "contact-001", "c0ntactP@ss")
		},
		"contact-transfer-query-no-auth": func() interface{} {
			return frames.NewContactTransfer(frames.TransferOpQuery, "contact-001", "")
		},
		"host-check": func() interface{} {
			c := &frames.HostCheckType{}
			c.SetMultiHost([]string{"ns1.example.id"})
			return c
		},
		"host-info": func() interface{} {
			i := &frames.HostInfoType{}
			i.SetHost("ns1.example.id")
			return i
		},
		"host-create": func() interface{} {
			c := &frames.HostCreateType{}
			c.SetHost("ns1.example.id")
			c.AddAddr(frames.HostAddress{Address: "192.0.2.10", IP: frames.HostIPv4})
			c.AddAddr(frames.HostAddress{Address: "2001:db8::10", IP: frames.HostIPv6})
			return c
		},
		"host-create-ip-unset": func() interface{} {
			c := &frames.HostCreateType{}
			c.SetHost("ns1.example.id")
			c.AddAddr(frames.HostAddress{Address: "192.0.2.10"})
			c.AddAddr(frames.HostAddress{Address: "2001:db8::10"})
			return c
		},
		"host-update": func() interface{} {
			u := &frames.HostUpdateType{}
			u.SetHost("ns1.example.id")
			u.AddAddr(frames.HostAddress{Address: "192.0.2.11", IP: frames.HostIPv4})
			u.RemoveAddr(frames.HostAddress{Address: "192.0.2.10", IP: frames.HostIPv4})
			u.AddStatus(frames.HostStatus{HostStatusType: frames.HostStatusClientUpdateProhibited})
			u.ChangeHost("ns2.example.id")
			return u
		},
		"host-delete": func() interface{} {
			d := &frames.HostDeleteType{}
			d.SetHost("ns1.example.id")
			return d
		},
	}

	for name, build := range frameOf {
		t.Run(name, func(t *testing.T) {
			frame := build()
			if v, ok := frame.(Validator); ok {
				if err := v.Validate(); err != nil {
					t.Fatalf("Validate: %v", err)
				}
			}
			xsdValidate(t, name, encodeFor(t, frame))
		})
	}
}

// TestTemplatesValidateAgainstXSD validates every reference template and golden
// fixture in the repository.
func TestTemplatesValidateAgainstXSD(t *testing.T) {
	var files []string
	for _, root := range []string{filepath.Join("..", "xml"), filepath.Join("..", "test", "testdata", "golden")} {
		_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() && strings.HasSuffix(p, ".xml") {
				files = append(files, p)
			}
			return nil
		})
	}
	if len(files) == 0 {
		t.Skip("no templates found")
	}
	for _, f := range files {
		f := f
		t.Run(strings.TrimPrefix(f, "../"), func(t *testing.T) {
			doc, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			xsdValidate(t, strings.ReplaceAll(strings.TrimPrefix(f, "../"), "/", "_"), doc)
		})
	}
}
