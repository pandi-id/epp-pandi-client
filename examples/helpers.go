package examples

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// ───────────────────────────────────────────────────────────────────────────────
// Helpers used across all example functions to keep the per-example code
// focused on the EPP command being demonstrated. Each example follows a
// consistent four-step structure:
//
//   1. Build the request  — populate a frames.XxxType struct
//   2. Preview the wire   — print the XML the client will send
//   3. Send + receive     — call client.XxxXxx(ctx, frame)
//   4. Parse + use        — unmarshal the response and access typed fields
//
// The helpers below cover steps 2, 3-printing, and the parse/validate part of
// step 4. They are not exported; downstream code should adapt the patterns in
// the example bodies to its own error-handling needs.
// ───────────────────────────────────────────────────────────────────────────────

// printSection writes a labelled divider so the request, response, and parsed
// output sections in example logs are visually distinct.
func printSection(title string) {
	const width = 60
	bar := strings.Repeat("─", width-len(title)-3)
	fmt.Printf("\n── %s %s\n", title, bar)
}

// previewRequest encodes the supplied frame and prints the XML that the client
// would send for it.
//
// The actual bytes written to the EPP server include:
//   - a 4-byte big-endian length prefix (RFC 5734 §4); and
//   - a <clTRID> child of <command> injected by the configured
//     TransactionIDGenerator (RFC 5730 §2.5).
//
// previewRequest omits both of these because they are framing concerns, not
// part of the EPP command the caller built.
func previewRequest(frame interface{}) {
	raw, err := epp.Encode(frame, epp.ClientXMLAttributes())
	if err != nil {
		fmt.Printf("[preview encode error: %v]\n", err)
		return
	}
	fmt.Println(string(raw))
}

// printResponse prints the raw XML the server returned. The bytes are shown
// exactly as received from the wire (after the 4-byte length header has been
// stripped by the EPP reader).
func printResponse(raw []byte) {
	fmt.Println(string(raw))
}

// parseResponse unmarshals raw into a frames.Response, populating ResultData
// and Extension with the supplied destinations (either may be nil).
//
// The returned error reflects EPP-level outcome:
//
//   - nil       — the server returned a 1xxx success code; resp is populated
//   - non-nil   — parsing failed, the result element is missing, or the EPP
//                 result code is in the 2xxx error range
//
// Transport errors (network, TLS, EOF) are surfaced earlier by the client and
// never reach this function.
func parseResponse(raw []byte, resultData, extension interface{}) (*frames.Response, error) {
	resp := &frames.Response{
		ResultData: resultData,
		Extension:  extension,
	}
	if err := xml.Unmarshal(raw, resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	if len(resp.Result) == 0 {
		return resp, fmt.Errorf("response missing <result> element")
	}
	r := resp.Result[0]
	if r.Code >= 2000 {
		return resp, fmt.Errorf("EPP error %d: %s", r.Code, r.Message)
	}
	return resp, nil
}

// printResult writes a uniform summary of the response envelope: result code,
// human-readable message, queued-message indicator, and transaction IDs.
// Call after parseResponse so every example produces the same top-of-output.
func printResult(resp *frames.Response) {
	if len(resp.Result) == 0 {
		fmt.Println("Result Code   : (missing)")
		return
	}
	r := resp.Result[0]
	fmt.Printf("Result Code   : %d\n", r.Code)
	fmt.Printf("Result Message: %s\n", r.Message)

	if resp.MessageQ != nil && resp.MessageQ.Count > 0 {
		fmt.Printf("Messages Q    : %d pending (id=%s)\n", resp.MessageQ.Count, resp.MessageQ.ID)
	}
	if resp.TransactionID.ClientTransactionID != "" {
		fmt.Printf("Client TxnID  : %s\n", resp.TransactionID.ClientTransactionID)
	}
	if resp.TransactionID.ServerTransactionID != "" {
		fmt.Printf("Server TxnID  : %s\n", resp.TransactionID.ServerTransactionID)
	}
}

// formatTimePtr returns an RFC 3339 representation of t, or "" if t is nil.
// Useful for optional date fields in EPP response data.
func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

// formatTime returns an RFC 3339 representation of t, or "" if t is the zero time.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}
