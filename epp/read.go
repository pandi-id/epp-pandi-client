package epp

import (
	"encoding/binary"
	"fmt"
	"io"
)

func ReadEPPMessage(r io.Reader) ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, fmt.Errorf("read epp header: %w", err)
	}
	// total length termasuk 4 byte header
	total := binary.BigEndian.Uint32(hdr[:])
	if total < 5 || total > 10<<20 { // sanity check (min 5, max ~10MB)
		return nil, fmt.Errorf("invalid epp frame length: %d", total)
	}
	bodyLen := int(total) - 4
	body := make([]byte, bodyLen)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf("read epp body: %w", err)
	}
	return body, nil
}
