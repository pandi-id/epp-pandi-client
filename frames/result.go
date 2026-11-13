package frames

import "fmt"

// EPP result codes.
// RFC 5730 Section 3: https://www.rfc-editor.org/rfc/rfc5730.html#section-3
//
// 1xxx codes are success, 2xxx codes are errors. Codes ending in 5xx (1500,
// 2500, 2501, 2502) indicate the server is closing the connection.
const (
	CodeSuccess                       = 1000 // Command completed successfully
	CodeSuccessActionPending          = 1001 // Command completed successfully; action pending
	CodeSuccessNoMessages             = 1300 // Command completed successfully; no messages
	CodeSuccessAckToDequeue           = 1301 // Command completed successfully; ack to dequeue
	CodeSuccessEndingSession          = 1500 // Command completed successfully; ending session
	CodeUnknownCommand                = 2000 // Unknown command
	CodeSyntaxError                   = 2001 // Command syntax error
	CodeUseError                      = 2002 // Command use error
	CodeRequiredParameterMissing      = 2003 // Required parameter missing
	CodeParameterRangeError           = 2004 // Parameter value range error
	CodeParameterSyntaxError          = 2005 // Parameter value syntax error
	CodeUnimplementedVersion          = 2100 // Unimplemented protocol version
	CodeUnimplementedCommand          = 2101 // Unimplemented command
	CodeUnimplementedOption           = 2102 // Unimplemented option
	CodeUnimplementedExtension        = 2103 // Unimplemented extension
	CodeBillingFailure                = 2104 // Billing failure
	CodeNotEligibleForRenewal         = 2105 // Object is not eligible for renewal
	CodeNotEligibleForTransfer        = 2106 // Object is not eligible for transfer
	CodeAuthenticationError           = 2200 // Authentication error
	CodeAuthorizationError            = 2201 // Authorization error
	CodeInvalidAuthorizationInfo      = 2202 // Invalid authorization information
	CodeObjectPendingTransfer         = 2300 // Object pending transfer
	CodeObjectNotPendingTransfer      = 2301 // Object not pending transfer
	CodeObjectExists                  = 2302 // Object exists
	CodeObjectDoesNotExist            = 2303 // Object does not exist
	CodeObjectStatusProhibits         = 2304 // Object status prohibits operation
	CodeObjectAssociationProhibits    = 2305 // Object association prohibits operation
	CodeParameterPolicyError          = 2306 // Parameter value policy error
	CodeUnimplementedObjectService    = 2307 // Unimplemented object service
	CodeDataManagementPolicyViolation = 2308 // Data management policy violation
	CodeCommandFailed                 = 2400 // Command failed
	CodeCommandFailedClosing          = 2500 // Command failed; server closing connection
	CodeAuthErrorClosing              = 2501 // Authentication error; server closing connection
	CodeSessionLimitExceeded          = 2502 // Session limit exceeded; server closing connection
)

// Error is a non-success EPP <result>, usable with errors.As.
// RFC 5730 Section 2.6: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.6
type Error struct {
	Code    int
	Message string
	Reason  string // from <extValue><reason>, when present
}

func (e *Error) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("epp: %d %s: %s", e.Code, e.Message, e.Reason)
	}
	return fmt.Sprintf("epp: %d %s", e.Code, e.Message)
}

// ClosesSession reports whether the server closes the connection after this
// result (codes 1500, 2500, 2501, 2502).
func (e *Error) ClosesSession() bool { return closesSession(e.Code) }

// Transient reports whether retrying on a fresh session is reasonable
// (2400 command failed, 2500 closing, 2502 session limit).
func (e *Error) Transient() bool {
	return e.Code == CodeCommandFailed || e.Code == CodeCommandFailedClosing || e.Code == CodeSessionLimitExceeded
}

// CodeClosesSession reports whether a result code means the server closes
// the connection after the response (1500, 2500, 2501, 2502).
// RFC 5730 Section 3: https://www.rfc-editor.org/rfc/rfc5730.html#section-3
func CodeClosesSession(code int) bool { return closesSession(code) }

func closesSession(code int) bool {
	return code == CodeSuccessEndingSession || code == CodeCommandFailedClosing ||
		code == CodeAuthErrorClosing || code == CodeSessionLimitExceeded
}

// Code returns the first <result> code, or 0 when the response has none.
func (r *Response) Code() int {
	if len(r.Result) == 0 {
		return 0
	}
	return r.Result[0].Code
}

// Message returns the first <result> message.
func (r *Response) Message() string {
	if len(r.Result) == 0 {
		return ""
	}
	return r.Result[0].Message
}

// IsSuccess reports whether the first result code is in the 1xxx range.
// RFC 5730 Section 3: https://www.rfc-editor.org/rfc/rfc5730.html#section-3
func (r *Response) IsSuccess() bool {
	c := r.Code()
	return c >= 1000 && c < 2000
}

// ClosesSession reports whether the server ends the session after this response.
func (r *Response) ClosesSession() bool { return closesSession(r.Code()) }

// Err returns nil for a success result, otherwise an *Error describing the
// first failed <result>.
func (r *Response) Err() error {
	if len(r.Result) == 0 {
		return &Error{Code: 0, Message: "response contains no <result>"}
	}
	if r.IsSuccess() {
		return nil
	}
	res := r.Result[0]
	e := &Error{Code: res.Code, Message: res.Message}
	if res.ExternalValue != nil {
		e.Reason = res.ExternalValue.Reason
	}
	return e
}
