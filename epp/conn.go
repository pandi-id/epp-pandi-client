package epp

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/al0fayz/epp-pandi-client/frames"
)

type Client struct {
	// this is connection from epp
	Conn               net.Conn
	TLSConfig          *tls.Config
	InsecureSkipVerify bool // Skip server certificate verification (for development/testing)
}

// Close closes the EPP connection
func (c *Client) Close() error {
	if c.Conn != nil {
		return c.Conn.Close()
	}
	return nil
}

// IsConnected checks if the client has an active connection
func (c *Client) IsConnected() bool {
	return c.Conn != nil
}

func (client *Client) Connect(addr string) ([]byte, error) {
	// addr format: "epp.example.id:700" (host:port)
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("addr must be host:port: %w", err)
	}

	// === Secure TLS configuration ===
	// 1) Load Root CAs (server CA) - don't rely on InsecureSkipVerify
	rootCAs, err := x509.SystemCertPool()
	if err != nil || rootCAs == nil {
		rootCAs = x509.NewCertPool()
	}
	// If registry uses private CA, add to rootCAs:
	// caPEM, _ := os.ReadFile("registry-root-or-intermediate.pem")
	// rootCAs.AppendCertsFromPEM(caPEM)

	// 2) Ensure client.TLSConfig is properly configured
	if client.TLSConfig == nil {
		client.TLSConfig = &tls.Config{}
	}

	client.TLSConfig.ServerName = host // important for SNI
	client.TLSConfig.RootCAs = rootCAs // verify server
	client.TLSConfig.MinVersion = tls.VersionTLS12

	// Use InsecureSkipVerify flag - common for EPP development environments
	client.TLSConfig.InsecureSkipVerify = client.InsecureSkipVerify

	// NOTE: Certificates (client cert+key) should be set beforehand.
	// Ensure cert file contains leaf + intermediate(s) (do NOT include root).

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	d := tls.Dialer{Config: client.TLSConfig}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		log.Println(err.Error())
		return nil, fmt.Errorf("tls dial failed: %w", err)
	}

	// Optional: check TLS status for debugging
	if tlsConn, ok := conn.(*tls.Conn); ok {
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			conn.Close()
			return nil, fmt.Errorf("handshake failed: %w", err)
		}
		st := tlsConn.ConnectionState()
		// st.PeerCertificates= server chain; client cannot see "if client cert was sent",
		// but if server requests client-auth and CA matches, Go will send automatically.
		// If CA doesn't match → Go DOES NOT send client cert → server considers "no client cert".
		/**
		Add log client certificate
		"""
		--SSL Information--
		Client Certificate Hash: %s
		SSL Protocol: %s
		Cipher Suite: %s
		Not Before: %s
		Not After: %s
		Client Certificate Type: %s
		Client Certificate Length: %s
		"""
		*/
		// Log SSL information
		if len(st.PeerCertificates) > 0 {
			cert := st.PeerCertificates[0] // Assuming the first is the client cert if sent
			log.Printf(`--SSL Information--
	Client Certificate Hash: %x
	SSL Protocol: %v
	Cipher Suite: %v
	Not Before: %s
	Not After: %s
	Client Certificate Type: %s
	Client Certificate Length: %d
	`, cert.SerialNumber, st.Version, st.CipherSuite, cert.NotBefore, cert.NotAfter, cert.PublicKeyAlgorithm, len(cert.Raw))
		} else {
			log.Println("--SSL Information-- No client certificate sent")
		}
	}

	// Read EPP greeting (using 4-byte length framing)
	greeting, err := ReadEPPMessage(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("read greeting failed: %w", err)
	}

	client.Conn = conn
	return greeting, nil
}

// Send will send data to the server.
func (c *Client) Send(data []byte) ([]byte, error) {
	if c.Conn == nil {
		return nil, fmt.Errorf("connection is nil")
	}

	err := WriteMessage(c.Conn, data)
	if err != nil {
		_ = c.Conn.Close()
		return nil, fmt.Errorf("write message failed: %w", err)
	}

	_ = c.Conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	msg, err := ReadEPPMessage(c.Conn)
	if err != nil {
		_ = c.Conn.Close()
		return nil, fmt.Errorf("read message failed: %w", err)
	}

	return msg, nil
}

// Login will perform a login to an EPP server.
func (c *Client) Login(username, password string) ([]byte, error) {
	login := frames.Login{
		ClientID: username,
		Password: password,
		Options: frames.LoginOptions{
			Version:  "1.0",
			Language: "en",
		},
		Services: frames.LoginServices{
			ObjectURI: []string{
				"urn:ietf:params:xml:ns:domain-1.0",
				"urn:ietf:params:xml:ns:contact-1.0",
				"urn:ietf:params:xml:ns:host-1.0",
			},
			ServiceExtension: frames.LoginServiceExtension{
				ExtensionURI: []string{
					"urn:ietf:params:xml:ns:secDNS-1.0",
					"urn:ietf:params:xml:ns:secDNS-1.1",
				},
			},
		},
	}

	encoded, err := Encode(login, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(encoded)
}

func (c *Client) Logout() ([]byte, error) {
	logout := frames.Logout{}
	encoded, err := Encode(logout, ClientXMLAttributes())
	if err != nil {
		return nil, err
	}
	return c.Send(encoded)
}
