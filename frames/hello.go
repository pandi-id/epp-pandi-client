package frames

// Hello represents the EPP <hello> command, which asks the server to resend
// its <greeting>. It carries no clTRID and is commonly used as a keep-alive.
// RFC 5730 Section 2.3: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.3
type Hello struct {
	Hello EmptyTag `xml:"hello"`
}
