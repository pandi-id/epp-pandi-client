package epp

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"

	"go.uber.org/zap"
)

const (
	// MaxEPPMessageSize is the maximum allowed EPP message size per RFC 5734 Section 4.
	// RFC 5734 Section 4: https://www.rfc-editor.org/rfc/rfc5734.html#section-4
	MaxEPPMessageSize = 16 * 1024 * 1024 // 16 MB
	MaxReadLimit      = 16 * 1024 * 1024 // 16 MB
)

// readEPPMessage reads one full EPP message from the connection using the client's logger.
// RFC 5734 Section 4: https://www.rfc-editor.org/rfc/rfc5734.html#section-4
//
// EPP messages are framed with a 4-byte big-endian length header (including the header itself).
func (c *Client) readEPPMessage(conn net.Conn) ([]byte, error) {
	c.Logger.Debug("Reading 4-byte length header")

	lengthBytes := make([]byte, 4)
	_, err := io.ReadFull(conn, lengthBytes)
	if err != nil {
		c.Logger.Error("Failed to read length header", zap.Error(err))
		return nil, fmt.Errorf("failed to read length header: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBytes)
	c.Logger.Debug("Message length received", zap.Uint32("bytes", length))

	if length < 4 || length > MaxEPPMessageSize {
		return nil, fmt.Errorf("invalid message length: %d (max: %d)", length, MaxEPPMessageSize)
	}

	messageBytes := make([]byte, length-4)
	limitedReader := io.LimitReader(conn, int64(length-4))
	_, err = io.ReadFull(limitedReader, messageBytes)
	if err != nil {
		c.Logger.Error("Failed to read message body", zap.Error(err))
		return nil, fmt.Errorf("failed to read message body: %w", err)
	}

	c.Logger.Debug("Message read successfully", zap.Int("bytes", len(messageBytes)))
	return messageBytes, nil
}

// ReadEPPMessage reads one full EPP message from conn.
// RFC 5734 Section 4: https://www.rfc-editor.org/rfc/rfc5734.html#section-4
//
// Deprecated: Use Client.readEPPMessage for structured logging support.
// This package-level shim is retained for backward compatibility (e.g. utils.go ReadMessage).
func ReadEPPMessage(conn net.Conn) ([]byte, error) {
	c := &Client{Logger: zap.NewNop()}
	return c.readEPPMessage(conn)
}
