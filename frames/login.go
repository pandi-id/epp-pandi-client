package frames

import "fmt"

// Login represents the EPP <login> command.
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
//
// Element order follows epp-1.0.xsd loginType: clID, pw, newPW?, options,
// svcs. <svcExtension> is only emitted when at least one extURI is requested,
// because the schema requires it to contain one or more <extURI>.
type Login struct {
	ClientID    string        `xml:"command>login>clID"`
	Password    string        `xml:"command>login>pw"`
	NewPassword string        `xml:"command>login>newPW,omitempty"`
	Options     LoginOptions  `xml:"command>login>options"`
	Services    LoginServices `xml:"command>login>svcs"`
}

// LoginOptions is <options>: protocol version and response language.
type LoginOptions struct {
	Version  string `xml:"version"`
	Language string `xml:"lang"`
}

// LoginServices is <svcs>: the object URIs and, optionally, extension URIs
// the client intends to use during the session.
type LoginServices struct {
	ObjectURI        []string               `xml:"objURI"`
	ServiceExtension *LoginServiceExtension `xml:"svcExtension,omitempty"`
}

// LoginServiceExtension is <svcExtension> with one or more <extURI>.
type LoginServiceExtension struct {
	ExtensionURI []string `xml:"extURI"`
}

// NewLogin builds a login command; extURIs may be empty.
func NewLogin(clientID, password string, objURIs, extURIs []string) Login {
	l := Login{
		ClientID: clientID,
		Password: password,
		Options:  LoginOptions{Version: "1.0", Language: "en"},
		Services: LoginServices{ObjectURI: objURIs},
	}
	l.SetExtensionURIs(extURIs)
	return l
}

// SetExtensionURIs sets <svcExtension>, omitting the element when the list is empty.
func (l *Login) SetExtensionURIs(extURIs []string) {
	if len(extURIs) == 0 {
		l.Services.ServiceExtension = nil
		return
	}
	l.Services.ServiceExtension = &LoginServiceExtension{ExtensionURI: extURIs}
}

// Validate enforces the required elements of loginType.
// RFC 5730 Section 2.9.1.1: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.9.1.1
//
// Length limits from the schema (clIDType 3–16, pwType 6–16 characters) are
// checked as minimums only; several registries accept longer values.
func (l Login) Validate() error {
	if len(l.ClientID) < 3 {
		return fmt.Errorf("login: clID must be at least 3 characters (RFC 5730 clIDType)")
	}
	if len(l.Password) < 6 {
		return fmt.Errorf("login: pw must be at least 6 characters (RFC 5730 pwType)")
	}
	if l.NewPassword != "" && len(l.NewPassword) < 6 {
		return fmt.Errorf("login: newPW must be at least 6 characters (RFC 5730 pwType)")
	}
	if l.Options.Version == "" || l.Options.Language == "" {
		return fmt.Errorf("login: options version and lang are required")
	}
	if len(l.Services.ObjectURI) == 0 {
		return fmt.Errorf("login: at least one objURI is required")
	}
	if l.Services.ServiceExtension != nil && len(l.Services.ServiceExtension.ExtensionURI) == 0 {
		return fmt.Errorf("login: svcExtension must contain at least one extURI")
	}
	return nil
}
