// Package examples provides various examples for using the EPP client.
//
// Certificate Setup:
// Before running these examples, ensure you have valid certificate files:
// - test/cert.pem: Client certificate file (should contain certificate chain without root CA)
// - test/key.pem: Private key file corresponding to the certificate
//
// Configuration:
// Update the constants in config.go:
// - HOST: EPP server hostname
// - PORT: EPP server port (usually 700)
// - USERNAME: Your EPP login username
// - PASSWORD: Your EPP login password
// - CERTPATH: Path to certificate file (default: test/cert.pem)
// - KEYPATH: Path to private key file (default: test/key.pem)
//
// Usage:
// - Use Login() for production with proper certificate validation
// - Use LoginInsecure() only for testing with self-signed certificates
// - Use ExampleSecureLogin() to see secure connection in action
// - Use ExampleInsecureLogin() for testing purposes only
package examples

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"github.com/al0fayz/epp-pandi-client/epp"
)

func ExampleLogin() {
	client, err := createSecureClient()
	if err != nil {
		log.Fatalf("Failed to create secure client: %v", err)
	}
	defer client.Close()

	// Connect to EPP server
	host := HOST
	port := PORT
	url := net.JoinHostPort(host, port)

	_, err = client.Connect(url)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	// Login
	username := USERNAME
	password := PASSWORD
	if username == "" || password == "" {
		log.Fatal("USERNAME and PASSWORD must be set in config.go")
	}

	login, err := client.Login(username, password)
	if err != nil {
		log.Fatalf("Failed to login: %v", err)
	}
	fmt.Println("Login response:", string(login))

	// Logout
	logout, err := client.Logout()
	if err != nil {
		log.Fatalf("Failed to logout: %v", err)
	}
	fmt.Println("Logout response:", string(logout))
}

// ExampleSecureLogin demonstrates secure certificate loading and connection
func ExampleSecureLogin() {
	fmt.Println("=== Secure Login Example ===")

	// Create secure client (recommended for production)
	client, err := createSecureClient()
	if err != nil {
		log.Printf("Failed to create secure client: %v", err)
		log.Println("Tip: Make sure certificate files exist and are valid")
		return
	}
	defer client.Close()

	// Connect to EPP server
	host := HOST
	port := PORT
	url := net.JoinHostPort(host, port)

	fmt.Printf("Connecting to %s...\n", url)
	_, err = client.Connect(url)
	if err != nil {
		log.Printf("Failed to connect: %v", err)
		log.Println("Tip: Check network connectivity and certificate validity")
		return
	}

	// Login
	username := USERNAME
	password := PASSWORD
	if username == "" || password == "" {
		log.Println("USERNAME and PASSWORD must be set in config.go")
		return
	}

	fmt.Printf("Logging in as %s...\n", username)
	login, err := client.Login(username, password)
	if err != nil {
		log.Printf("Failed to login: %v", err)
		return
	}
	fmt.Println("Login successful!")
	fmt.Printf("Login response: %s\n", string(login))

	// Logout
	fmt.Println("Logging out...")
	logout, err := client.Logout()
	if err != nil {
		log.Printf("Failed to logout: %v", err)
		return
	}
	fmt.Println("Logout successful!")
	fmt.Printf("Logout response: %s\n", string(logout))
}

// ExampleInsecureLogin demonstrates insecure connection for testing
func ExampleInsecureLogin() {
	fmt.Println("\n=== Insecure Login Example (Testing Only) ===")
	fmt.Println("WARNING: This example uses InsecureSkipVerify=true")
	fmt.Println("Only use this for testing with self-signed certificates!")

	// Create insecure client (only for testing)
	client, err := createInsecureClient()
	if err != nil {
		log.Printf("Failed to create insecure client: %v", err)
		return
	}
	defer client.Close()

	// Connect to EPP server
	host := HOST
	port := PORT
	url := net.JoinHostPort(host, port)

	fmt.Printf("Connecting to %s (insecure mode)...\n", url)
	_, err = client.Connect(url)
	if err != nil {
		log.Printf("Failed to connect: %v", err)
		return
	}

	// Login
	username := USERNAME
	password := PASSWORD
	if username == "" || password == "" {
		log.Println("USERNAME and PASSWORD must be set in config.go")
		return
	}

	fmt.Printf("Logging in as %s...\n", username)
	_, err = client.Login(username, password)
	if err != nil {
		log.Printf("Failed to login: %v", err)
		return
	}
	fmt.Println("Login successful!")

	// Logout
	fmt.Println("Logging out...")
	_, err = client.Logout()
	if err != nil {
		log.Printf("Failed to logout: %v", err)
		return
	}
	fmt.Println("Logout successful!")
}

// createSecureClient creates a secure EPP client with proper certificate loading
func createSecureClient() (*epp.Client, error) {
	// Load client certificate
	certPath := CERTPATH
	keyPath := KEYPATH

	// Check if certificate files exist
	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("certificate file not found: %s", certPath)
	}
	if _, err := os.Stat(keyPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("key file not found: %s", keyPath)
	}

	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load certificate pair: %w", err)
	}

	// Load system root CAs
	rootCAs, err := x509.SystemCertPool()
	if err != nil || rootCAs == nil {
		rootCAs = x509.NewCertPool()
	}

	client := &epp.Client{
		TLSConfig: &tls.Config{
			Certificates:             []tls.Certificate{cert},
			RootCAs:                  rootCAs,
			ServerName:               "localhost", // Adjust as needed
			MinVersion:               tls.VersionTLS12,
			PreferServerCipherSuites: true,
		},
		InsecureSkipVerify: INSECURE_SKIP_VERIFY, // Use config setting
	}

	return client, nil
}

// createInsecureClient creates a client with InsecureSkipVerify for testing
// WARNING: Only use this for testing with self-signed certificates
func createInsecureClient() (*epp.Client, error) {
	// Load client certificate
	certPath := CERTPATH
	keyPath := KEYPATH

	// Check if certificate files exist
	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("certificate file not found: %s", certPath)
	}
	if _, err := os.Stat(keyPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("key file not found: %s", keyPath)
	}

	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load certificate pair: %w", err)
	}

	client := &epp.Client{
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
			VerifyPeerCertificate: func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
				cert, _ := x509.ParseCertificate(rawCerts[0])
				sum := sha256.Sum256(cert.Raw) // pin SHA-256 whole cert
				fmt.Println(sum)
				// expected := "ABCD...hex..." // isi fingerprint yang kamu pin
				// if strings.EqualFold(hex.EncodeToString(sum[:]), expected) {
				// 	return nil
				// }
				// return errors.New("server cert fingerprint mismatch")
				return nil
			},
		},
		InsecureSkipVerify: true, // WARNING: Only for testing,
	}

	return client, nil
}

// LoginInsecure establishes an insecure connection for testing purposes
// WARNING: Only use this for testing with self-signed certificates
func LoginInsecure() (*epp.Client, error) {
	client, err := createInsecureClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create insecure client: %w", err)
	}

	// Connect to EPP server
	host := HOST
	port := PORT
	url := net.JoinHostPort(host, port)

	_, err = client.Connect(url)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to %s: %w", url, err)
	}

	// Login with credentials
	username := USERNAME
	password := PASSWORD
	if username == "" || password == "" {
		client.Close()
		return nil, fmt.Errorf("USERNAME and PASSWORD must be set in config.go")
	}

	_, err = client.Login(username, password)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to login: %w", err)
	}

	return client, nil
}

// Login establishes a connection and logs in to the EPP server
func Login() (*epp.Client, error) {
	client, err := createSecureClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create secure client: %w", err)
	}

	// Connect to EPP server
	host := HOST
	port := PORT
	url := net.JoinHostPort(host, port)

	greeting, err := client.Connect(url)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to %s: %w", url, err)
	}

	fmt.Println("Server greeting:", string(greeting))

	// Login with credentials
	username := USERNAME
	password := PASSWORD
	if username == "" || password == "" {
		client.Close()
		return nil, fmt.Errorf("USERNAME and PASSWORD must be set in config.go")
	}

	resLogin, err := client.Login(username, password)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to login: %w", err)
	}

	fmt.Println("Login response:", string(resLogin))
	return client, nil
}

// ValidateCertificates checks if the certificate files exist and can be loaded
func ValidateCertificates() error {
	certPath := CERTPATH
	keyPath := KEYPATH

	fmt.Printf("Checking certificate files:\n")
	fmt.Printf("  Certificate: %s\n", certPath)
	fmt.Printf("  Private Key: %s\n", keyPath)

	// Check if files exist
	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		return fmt.Errorf("certificate file not found: %s", certPath)
	}
	if _, err := os.Stat(keyPath); os.IsNotExist(err) {
		return fmt.Errorf("key file not found: %s", keyPath)
	}

	// Try to load the certificate pair
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return fmt.Errorf("failed to load certificate pair: %w", err)
	}

	fmt.Printf("  ✓ Certificate files found and valid\n")
	fmt.Printf("  ✓ Certificate contains %d certificate(s)\n", len(cert.Certificate))

	return nil
}

// TestConnection attempts to connect with different security settings
func TestConnection() {
	fmt.Println("=== EPP Connection Test ===")

	// Run certificate test first
	TestCertificatesOnly()

	// Run connection test
	TestConnectionOnly()

	fmt.Println("\n=== Test Complete ===")
	if INSECURE_SKIP_VERIFY {
		fmt.Println("🔓 Certificate verification is DISABLED (suitable for development)")
	} else {
		fmt.Println("🔒 Certificate verification is ENABLED (suitable for production)")
	}
}

// TestCertificatesOnly tests just the certificate loading without attempting connection
func TestCertificatesOnly() {
	fmt.Println("=== Certificate Loading Test ===")

	// Test certificate validation
	err := ValidateCertificates()
	if err != nil {
		fmt.Printf("❌ Certificate validation failed: %v\n", err)
		fmt.Println("\n💡 This is expected if you haven't set up client certificates yet")
		fmt.Println("📝 To fix this:")
		fmt.Println("   1. Obtain client certificate files from your EPP registry")
		fmt.Println("   2. Place cert.pem in test/ directory")
		fmt.Println("   3. Place key.pem in test/ directory")
		return
	}

	fmt.Println("✅ Certificate files found and loaded successfully!")
	fmt.Printf("📁 Certificate path: %s\n", CERTPATH)
	fmt.Printf("🔑 Key path: %s\n", KEYPATH)
	fmt.Printf("🔒 InsecureSkipVerify: %v\n", INSECURE_SKIP_VERIFY)
}

// TestConnectionOnly tests connection without credentials (will fail at login but shows if TLS works)
func TestConnectionOnly() {
	fmt.Println("\n=== Connection Test (No Login) ===")

	// Check if we have credentials
	if USERNAME == "" || PASSWORD == "" {
		fmt.Println("⚠️  No USERNAME or PASSWORD configured")
		fmt.Println("📝 To test full login:")
		fmt.Println("   1. Set USERNAME in examples/config.go")
		fmt.Println("   2. Set PASSWORD in examples/config.go")
		fmt.Println("   3. Ensure HOST points to your EPP server")
		fmt.Printf("   Current HOST: %s:%s\n", HOST, PORT)
		return
	}

	// Test connection with current config
	client, err := Login()
	if err != nil {
		fmt.Printf("❌ Connection/Login failed: %v\n", err)

		// Provide specific guidance based on error type
		if strings.Contains(err.Error(), "certificate") {
			fmt.Println("\n💡 Certificate issue detected:")
			if INSECURE_SKIP_VERIFY {
				fmt.Println("   - InsecureSkipVerify is enabled (good for development)")
				fmt.Println("   - Check if your client certificate is valid")
			} else {
				fmt.Println("   - Consider setting INSECURE_SKIP_VERIFY = true for development")
			}
		} else if strings.Contains(err.Error(), "connection refused") || strings.Contains(err.Error(), "no such host") {
			fmt.Println("\n💡 Connection issue detected:")
			fmt.Printf("   - Check if EPP server is running at %s:%s\n", HOST, PORT)
			fmt.Println("   - Verify the HOST and PORT settings in config.go")
		}

		return
	}
	defer client.Close()

	fmt.Println("✅ Connection and login successful!")

	//other test

	// Test logout
	_, err = client.Logout()
	if err != nil {
		fmt.Printf("❌ Logout failed: %v\n", err)
	} else {
		fmt.Println("✅ Logout successful!")
	}
}
