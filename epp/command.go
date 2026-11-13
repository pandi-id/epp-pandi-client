package epp

import (
	"context"
	"fmt"
)

// CommandData is any frames.* command struct that marshals to an EPP <command>.
type CommandData interface{}

// Validator is implemented by frames that can check themselves against RFC
// constraints before being sent (e.g. DNSSEC mutual-exclusion rules).
type Validator interface {
	Validate() error
}

// sendCommand encodes data as an EPP command, injects a clTRID when a
// generator is configured, and sends it.
// RFC 5730 Section 2.5: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.5
func (c *Client) sendCommand(ctx context.Context, data CommandData, objectName string) ([]byte, error) {
	if data == nil {
		return nil, fmt.Errorf("%s command cannot be nil", objectName)
	}
	if v, ok := data.(Validator); ok {
		if err := v.Validate(); err != nil {
			return nil, fmt.Errorf("%s command invalid: %w", objectName, err)
		}
	}

	txnID := ""
	if c.TxnIDGenerator != nil {
		txnID = c.TxnIDGenerator.Generate()
	}

	encoded, err := EncodeWithTxnID(data, ClientXMLAttributes(), txnID)
	if err != nil {
		return nil, err
	}

	return c.Send(ctx, encoded)
}
