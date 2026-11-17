// Package epp is an EPP (Extensible Provisioning Protocol) client for domain
// registries: one TLS session per Client, a SessionPool for concurrency, and
// a method per EPP command whose request body is a frames type.
//
// RFC 5730 Section 2: https://www.rfc-editor.org/rfc/rfc5730.html#section-2
// RFC 5734 Section 2: https://www.rfc-editor.org/rfc/rfc5734.html#section-2
//
// Typical use:
//
//	client, _ := epp.NewClient(epp.WithStaticCertificate("client.crt", "client.key"))
//	client.ConnectContext(ctx, "epp.example.net:700")
//	client.Login(ctx, "registrar-id", "password")
//	raw, _ := client.CheckDomain(ctx, check)
//	resp, data, err := epp.Decode[frames.DomainCheckDataType](raw, nil)
//	client.Logout(ctx)
//
// Command methods return the raw response; Decode and DecodeResponse turn it
// into typed data and a *frames.Error for 2xxx results. Frames implementing
// Validate are checked before they are sent, and every frame the package can
// emit is validated against the IANA XML schemas in the test suite.
package epp
