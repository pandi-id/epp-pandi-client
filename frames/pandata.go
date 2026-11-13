package frames

import "time"

// Pending-action notifications are delivered through the <poll> queue when a
// command that returned 1001 ("action pending") completes. Decode a poll
// response with the matching *PanDataType as resData.

// DomainPanDataType is <domain:panData>.
// RFC 5731 Section 3.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.3
type DomainPanDataType struct {
	PanData DomainPanData `xml:"urn:ietf:params:xml:ns:domain-1.0 panData"`
}

// DomainPanData reports the outcome of a pending domain action.
type DomainPanData struct {
	Name   PendingActivationNotificationName `xml:"name"`
	PaTRID TransactionID                     `xml:"paTRID"`
	PaDate time.Time                         `xml:"paDate"`
}

// ContactPanDataType is <contact:panData>.
// RFC 5733 Section 3.3: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.3
type ContactPanDataType struct {
	PanData ContactPanData `xml:"urn:ietf:params:xml:ns:contact-1.0 panData"`
}

// ContactPanData reports the outcome of a pending contact action.
type ContactPanData struct {
	ID     PendingActivationNotificationName `xml:"id"`
	PaTRID TransactionID                     `xml:"paTRID"`
	PaDate time.Time                         `xml:"paDate"`
}

// HostPanDataType is <host:panData>.
// RFC 5732 Section 3.3: https://www.rfc-editor.org/rfc/rfc5732.html#section-3.3
type HostPanDataType struct {
	PanData HostPanData `xml:"urn:ietf:params:xml:ns:host-1.0 panData"`
}

// HostPanData reports the outcome of a pending host action.
type HostPanData struct {
	Name   PendingActivationNotificationName `xml:"name"`
	PaTRID TransactionID                     `xml:"paTRID"`
	PaDate time.Time                         `xml:"paDate"`
}
