package epp

import (
	"strings"
	"testing"

	"github.com/pandi-id/epp-pandi-client/v2/frames"
)

// An address without IP must not be sent as ip="" (host-1.0.xsd ipType is
// v4 | v6); the version is inferred from the address instead.
func TestHostAddressIPInferred(t *testing.T) {
	addrs := []frames.HostAddress{{Address: "192.0.2.10"}, {Address: "2001:db8::10"}, {Address: "192.0.2.11", IP: frames.HostIPv4}}

	c := &frames.HostCreateType{}
	c.SetHost("ns1.example.id")
	u := &frames.HostUpdateType{}
	u.SetHost("ns1.example.id")
	d := &frames.DomainCreateType{}
	d.SetDomain("example.id")
	d.SetAuthInfo("Str0ngP@ss")
	for _, a := range addrs {
		c.AddAddr(a)
		u.AddAddr(a)
	}
	d.AddHostAttr(frames.HostAttribute{HostName: "ns1.example.id", HostAddress: addrs})

	for name, frame := range map[string]interface{}{"host-create": c, "host-update": u, "domain-create": d} {
		out := string(encodeFor(t, frame))
		if strings.Contains(out, `ip=""`) {
			t.Errorf("%s: empty ip attribute:\n%s", name, out)
		}
		for _, want := range []string{`ip="v4">192.0.2.10<`, `ip="v6">2001:db8::10<`, `ip="v4">192.0.2.11<`} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: missing %s:\n%s", name, want, out)
			}
		}
	}
}

// RFC 5733 Section 3.1.3: authInfo is optional for a transfer query; a
// transfer request still needs it (Section 3.2.4).
func TestContactTransferAuthInfo(t *testing.T) {
	if err := frames.NewContactTransfer(frames.TransferOpQuery, "contact-001", "").Validate(); err != nil {
		t.Errorf("query without authInfo: %v", err)
	}
	if err := frames.NewContactTransfer(frames.TransferOpRequest, "contact-001", "").Validate(); err == nil {
		t.Error("request without authInfo accepted")
	}
}
