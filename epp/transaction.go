package epp

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync/atomic"
	"time"
)

// defaultTransactionIDPrefix is used when the caller passes an empty prefix.
const defaultTransactionIDPrefix = "EPP"

// TransactionIDGenerator generates unique client transaction IDs (clTRID) of
// the form "<prefix>-<unix-ms>-<counter>-<random-hex>".
//
// RFC 5730 Section 2.5: https://www.rfc-editor.org/rfc/rfc5730.html#section-2.5
//
// clTRIDs SHOULD be unique within the scope of a registrar so that responses,
// notifications, and audit logs can be correlated back to the issuing command.
// The 4-byte random suffix provides ~32 bits of additional uniqueness on top
// of the monotonically increasing counter and millisecond timestamp.
type TransactionIDGenerator struct {
	prefix  string
	counter uint64
}

// NewTransactionIDGenerator constructs a generator. An empty prefix is
// replaced with defaultTransactionIDPrefix.
func NewTransactionIDGenerator(prefix string) *TransactionIDGenerator {
	if prefix == "" {
		prefix = defaultTransactionIDPrefix
	}
	return &TransactionIDGenerator{prefix: prefix}
}

// Generate returns a new transaction ID. Concurrency-safe.
//
// If the system entropy source is unavailable, the random suffix is replaced
// with a counter-derived fallback so that the call never fails. This trades
// a small reduction in uniqueness for caller robustness — RFC 5730 only
// requires per-registrar uniqueness, which the counter+timestamp already
// satisfies.
func (t *TransactionIDGenerator) Generate() string {
	count := atomic.AddUint64(&t.counter, 1)
	timestamp := time.Now().UnixMilli()

	randomBytes := make([]byte, 4)
	if _, err := rand.Read(randomBytes); err != nil {
		// Fallback: derive 4 bytes deterministically from counter+timestamp.
		// Uniqueness is still preserved by the counter component.
		randomBytes[0] = byte(count >> 24)
		randomBytes[1] = byte(count >> 16)
		randomBytes[2] = byte(timestamp >> 8)
		randomBytes[3] = byte(timestamp)
	}

	return fmt.Sprintf("%s-%d-%d-%s", t.prefix, timestamp, count, hex.EncodeToString(randomBytes))
}

// SetPrefix updates the prefix used by future Generate calls.
// Not safe to call concurrently with Generate.
func (t *TransactionIDGenerator) SetPrefix(prefix string) {
	if prefix == "" {
		prefix = defaultTransactionIDPrefix
	}
	t.prefix = prefix
}
