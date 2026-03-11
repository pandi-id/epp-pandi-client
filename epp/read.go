package epp

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
)

const (
	MaxEPPMessageSize = 512 * 1024
	MaxReadLimit      = 1024 * 1024
)

func ReadEPPMessage(conn net.Conn) ([]byte, error) {
	log.Println("Reading 4-byte length header...")

	lengthBytes := make([]byte, 4)
	_, err := io.ReadFull(conn, lengthBytes)
	if err != nil {
		log.Printf("Failed to read length header: %v", err)
		return nil, fmt.Errorf("failed to read length header: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBytes)
	log.Printf("Message length: %d bytes", length)

	if length < 4 || length > MaxEPPMessageSize {
		return nil, fmt.Errorf("invalid message length: %d (max: %d)", length, MaxEPPMessageSize)
	}

	messageBytes := make([]byte, length-4)
	limitedReader := io.LimitReader(conn, int64(length-4))
	_, err = io.ReadFull(limitedReader, messageBytes)
	if err != nil {
		log.Printf("Failed to read message body: %v", err)
		return nil, fmt.Errorf("failed to read message body: %w", err)
	}

	log.Printf("Message read successfully: %d bytes", len(messageBytes))
	return messageBytes, nil
}
