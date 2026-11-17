package examples

import (
	"fmt"
	"os"
	"time"

	"github.com/teknispandi/epp-pandi-client/v2/frames"
)

// InspectSMD parses a TMCH Signed Mark Data file and prints what it proves.
// RFC 7848: https://www.rfc-editor.org/rfc/rfc7848.html
//
// Use it to pre-check a sunrise application: the label must be listed in the
// mark and the current time must fall inside notBefore..notAfter. The XML
// signature is not verified here; the registry verifies it.
func InspectSMD(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	smd, err := frames.ParseSMD(raw)
	if err != nil {
		return err
	}
	sm := smd.SignedMark
	fmt.Printf("SMD ID:     %s\n", sm.ID)
	fmt.Printf("Issuer:     %s (%s)\n", sm.IssuerInfo.Org, sm.IssuerInfo.IssuerID)
	fmt.Printf("Valid:      %s → %s\n", sm.NotBefore.Format("2006-01-02"), sm.NotAfter.Format("2006-01-02"))
	for _, t := range sm.Mark.Trademarks {
		fmt.Printf("Trademark:  %s (%s, reg %s) labels=%v\n", t.MarkName, t.Jurisdiction, t.RegNum, t.Labels)
	}
	for _, t := range sm.Mark.TreatyOrStatutes {
		fmt.Printf("Treaty:     %s labels=%v\n", t.MarkName, t.Labels)
	}
	for _, c := range sm.Mark.Courts {
		fmt.Printf("Court:      %s (%s) labels=%v\n", c.MarkName, c.CourtName, c.Labels)
	}
	if err := sm.ValidAt(time.Now()); err != nil {
		fmt.Printf("Status:     NOT VALID: %v\n", err)
	} else {
		fmt.Printf("Status:     valid now\n")
	}
	fmt.Printf("Base64:     %d bytes ready for <smd:encodedSignedMark>\n", len(smd.Encoded))
	return nil
}
