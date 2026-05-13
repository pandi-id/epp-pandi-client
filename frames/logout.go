package frames

// LogoutBody is the empty element body for the EPP <logout> command.
type LogoutBody struct{}

// Logout represents an EPP logout command.
// RFC 5730 Section 2.9.1.2: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.2
//
// Produces <command><logout/></command>. The clTRID element is injected as a
// sibling of <logout> by the encoder when a transaction ID generator is configured.
type Logout struct {
	Logout LogoutBody `xml:"command>logout"`
}
