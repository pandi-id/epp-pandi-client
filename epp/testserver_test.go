package epp

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"fmt"
	"io"
	"math/big"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// fakeEPPServer is a minimal in-process EPP server over TLS used by unit tests.
// It sends a greeting on connect and answers every command with a canned
// response: 1000 for anything, 1500 for <logout/>, and the greeting for <hello/>.
// RFC 5734 Section 4 framing is honoured (4-byte big-endian length prefix).
type fakeEPPServer struct {
	ln       net.Listener
	cert     tls.Certificate
	Addr     string
	Sessions atomic.Int32 // number of connections accepted
	Commands atomic.Int32 // number of commands answered
	Logouts  atomic.Int32
	Delay    time.Duration // artificial response delay

	// respond, when set, answers commands other than <hello> and <logout>;
	// a nil return falls back to the canned 1000 response.
	respond func(req []byte) []byte
}

const fakeGreeting = `<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0">
  <greeting>
    <svID>fake EPP</svID>
    <svDate>2026-01-01T00:00:00.0Z</svDate>
    <svcMenu>
      <version>1.0</version>
      <lang>en</lang>
      <lang>id</lang>
      <objURI>urn:ietf:params:xml:ns:domain-1.0</objURI>
      <objURI>urn:ietf:params:xml:ns:contact-1.0</objURI>
      <objURI>urn:ietf:params:xml:ns:host-1.0</objURI>
      <svcExtension>
        <extURI>urn:ietf:params:xml:ns:secDNS-1.1</extURI>
        <extURI>urn:ietf:params:xml:ns:rgp-1.0</extURI>
      </svcExtension>
    </svcMenu>
    <dcp><access><all/></access><statement><purpose><admin/><prov/></purpose><recipient><ours/><public/></recipient><retention><stated/></retention></statement></dcp>
  </greeting>
</epp>`

const fakeOK = `<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0"><response><result code="1000"><msg>Command completed successfully</msg></result><trID><clTRID>%s</clTRID><svTRID>SV-1</svTRID></trID></response></epp>`

const fakeLogout = `<?xml version="1.0" encoding="UTF-8"?>
<epp xmlns="urn:ietf:params:xml:ns:epp-1.0"><response><result code="1500"><msg>Command completed successfully; ending session</msg></result><trID><svTRID>SV-2</svTRID></trID></response></epp>`

func selfSignedCert(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func newFakeEPPServer(t *testing.T) *fakeEPPServer {
	t.Helper()
	return newFakeEPPServerWithResponder(t, nil)
}

// newFakeEPPServerWithResponder is newFakeEPPServer with custom answers.
// respond is set before the server starts accepting, so handlers read it
// without a data race.
func newFakeEPPServerWithResponder(t *testing.T, respond func(req []byte) []byte) *fakeEPPServer {
	t.Helper()
	cert := selfSignedCert(t)
	cfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequestClientCert,
		MinVersion:   tls.VersionTLS12,
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := &fakeEPPServer{ln: ln, cert: cert, Addr: ln.Addr().String(), respond: respond}
	go s.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return s
}

func (s *fakeEPPServer) serve() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.Sessions.Add(1)
		go s.handle(conn)
	}
}

func writeFrame(w io.Writer, body []byte) error {
	hdr := make([]byte, 4)
	binary.BigEndian.PutUint32(hdr, uint32(len(body)+4))
	if _, err := w.Write(hdr); err != nil {
		return err
	}
	_, err := w.Write(body)
	return err
}

func readFrame(r io.Reader) ([]byte, error) {
	hdr := make([]byte, 4)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr)
	body := make([]byte, n-4)
	_, err := io.ReadFull(r, body)
	return body, err
}

func (s *fakeEPPServer) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	if err := writeFrame(conn, []byte(fakeGreeting)); err != nil {
		return
	}
	for {
		req, err := readFrame(conn)
		if err != nil {
			return
		}
		if s.Delay > 0 {
			time.Sleep(s.Delay)
		}
		s.Commands.Add(1)
		switch {
		case bytes.Contains(req, []byte("<hello")):
			_ = writeFrame(conn, []byte(fakeGreeting))
		case bytes.Contains(req, []byte("<logout")):
			s.Logouts.Add(1)
			_ = writeFrame(conn, []byte(fakeLogout))
			return // RFC 5730 §2.9.1.2: server ends the session
		default:
			if s.respond != nil {
				if resp := s.respond(req); resp != nil {
					_ = writeFrame(conn, resp)
					continue
				}
			}
			clTRID := extractBetween(req, "<clTRID>", "</clTRID>")
			_ = writeFrame(conn, []byte(fmtOK(clTRID)))
		}
	}
}

func fmtOK(clTRID string) string { return fmt.Sprintf(fakeOK, clTRID) }

func extractBetween(b []byte, start, end string) string {
	i := bytes.Index(b, []byte(start))
	if i < 0 {
		return ""
	}
	rest := b[i+len(start):]
	j := bytes.Index(rest, []byte(end))
	if j < 0 {
		return ""
	}
	return string(rest[:j])
}

// clientOptsFor returns options that let a Client connect to the fake server.
func (s *fakeEPPServer) clientOpts(extra ...ClientOption) []ClientOption {
	opts := []ClientOption{
		WithTLSConfig(&tls.Config{Certificates: []tls.Certificate{s.cert}}),
		WithInsecureSkipVerify(true),
		WithTransactionID("TEST"),
	}
	return append(opts, extra...)
}
