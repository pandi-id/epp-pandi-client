package epp

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// TransactionIDGenerator produces unique client transaction identifiers.
// RFC 5730 Section 2.5: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.5
//
// clTRIDType allows 3–64 characters. The generated form
// "<prefix>-<unix ms>-<counter>-<8 hex>" stays well under that limit for any
// prefix up to ~30 characters.
type TransactionIDGenerator struct {
	mu      sync.RWMutex
	prefix  string
	counter uint64
}

// NewTransactionIDGenerator creates a generator; an empty prefix defaults to "EPP".
func NewTransactionIDGenerator(prefix string) *TransactionIDGenerator {
	if prefix == "" {
		prefix = "EPP"
	}
	return &TransactionIDGenerator{prefix: prefix}
}

// Generate returns a new unique clTRID. Safe for concurrent use.
func (t *TransactionIDGenerator) Generate() string {
	count := atomic.AddUint64(&t.counter, 1)
	timestamp := time.Now().UnixMilli()
	randomBytes := make([]byte, 4)
	if _, err := rand.Read(randomBytes); err != nil {
		// crypto/rand failure is unrecoverable; uniqueness of clTRID is a security requirement.
		panic(fmt.Sprintf("epp: crypto/rand unavailable: %v", err))
	}

	t.mu.RLock()
	prefix := t.prefix
	t.mu.RUnlock()

	return fmt.Sprintf("%s-%d-%d-%s", prefix, timestamp, count, hex.EncodeToString(randomBytes))
}

// SetPrefix changes the prefix used for subsequent IDs. Safe for concurrent use.
func (t *TransactionIDGenerator) SetPrefix(prefix string) {
	if prefix == "" {
		prefix = "EPP"
	}
	t.mu.Lock()
	t.prefix = prefix
	t.mu.Unlock()
}
