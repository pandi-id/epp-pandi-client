package epp

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
)

// Contoh implementasi ReadEPPMessage dengan logging
func ReadEPPMessage(conn net.Conn) ([]byte, error) {
	log.Println("Reading 4-byte length header...")

	// Read 4-byte length header
	lengthBytes := make([]byte, 4)
	_, err := io.ReadFull(conn, lengthBytes)
	if err != nil {
		log.Printf("Failed to read length header: %v", err)
		return nil, fmt.Errorf("failed to read length header: %w", err)
	}

	// Convert to message length
	length := binary.BigEndian.Uint32(lengthBytes)
	log.Printf("Message length: %d bytes", length)

	if length < 4 || length > 1024*1024 { // Max 1MB
		return nil, fmt.Errorf("invalid message length: %d", length)
	}

	// Read the actual message (length includes the 4-byte header)
	messageBytes := make([]byte, length-4)
	_, err = io.ReadFull(conn, messageBytes)
	if err != nil {
		log.Printf("Failed to read message body: %v", err)
		return nil, fmt.Errorf("failed to read message body: %w", err)
	}

	log.Printf("Message read successfully: %d bytes", len(messageBytes))
	return messageBytes, nil
}
