package epp

import (
	"context"
	"fmt"
)

type CommandData interface{}

func (c *Client) sendCommand(ctx context.Context, data CommandData, errMsg string) ([]byte, error) {
	if data == nil {
		return nil, fmt.Errorf("%s cannot be nil", errMsg)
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
