package epp

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"

	"go.uber.org/zap"
)

// MaxEPPMessageSize bounds a single EPP frame. RFC 5734 does not fix a limit;
// 16 MiB is far above any real response and protects against a hostile length
// header.
// RFC 5734 Section 4: https://www.rfc-editor.org/rfc/rfc5734.html#section-4
const MaxEPPMessageSize = 16 * 1024 * 1024

// readEPPMessage reads one length-prefixed EPP frame from conn.
// RFC 5734 Section 4: https://www.rfc-editor.org/rfc/rfc5734.html#section-4
//
// The 4-byte big-endian header holds the total length including the header itself.
func (c *Client) readEPPMessage(conn net.Conn) ([]byte, error) {
	lengthBytes := make([]byte, 4)
	if _, err := io.ReadFull(conn, lengthBytes); err != nil {
		return nil, fmt.Errorf("failed to read length header: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBytes)
	if length < 4 || length > MaxEPPMessageSize {
		return nil, fmt.Errorf("invalid message length: %d (max: %d)", length, MaxEPPMessageSize)
	}

	messageBytes := make([]byte, length-4)
	if _, err := io.ReadFull(conn, messageBytes); err != nil {
		return nil, fmt.Errorf("failed to read message body: %w", err)
	}

	c.Logger.Debug("EPP frame read", zap.Uint32("bytes", length))
	return messageBytes, nil
}
