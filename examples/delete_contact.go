package examples

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/al0fayz/epp-pandi-client/epp"
	"github.com/al0fayz/epp-pandi-client/frames"
)

// DeleteContact permanently removes a contact object.
// RFC 5733 Section 3.2.2: https://www.rfc-editor.org/rfc/rfc5733.html#section-3.2.2
func DeleteContact(client *epp.Client) {
	frame := &frames.ContactDeleteType{}
	frame.SetContactId("example-123456")

	raw, err := client.DeleteContact(context.Background(), frame)
	if err != nil {
		fmt.Printf("DeleteContact error: %v\n", err)
		return
	}

	resp := &frames.Response{}
	if err := xml.Unmarshal(raw, resp); err != nil {
		fmt.Printf("unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Result Code    : %d\n", resp.Result[0].Code)
	fmt.Printf("Result Message : %s\n", resp.Result[0].Message)
}
