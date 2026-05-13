package epp

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync/atomic"
	"time"
)

type TransactionIDGenerator struct {
	prefix  string
	counter uint64
}

func NewTransactionIDGenerator(prefix string) *TransactionIDGenerator {
	if prefix == "" {
		prefix = "EPP"
	}
	return &TransactionIDGenerator{
		prefix:  prefix,
		counter: 0,
	}
}

func (t *TransactionIDGenerator) Generate() string {
	count := atomic.AddUint64(&t.counter, 1)
	timestamp := time.Now().UnixMilli()
	randomBytes := make([]byte, 4)
	if _, err := rand.Read(randomBytes); err != nil {
		// crypto/rand failure is unrecoverable; uniqueness of clTRID is a security requirement.
		panic(fmt.Sprintf("epp: crypto/rand unavailable: %v", err))
	}
	randomHex := hex.EncodeToString(randomBytes)

	return fmt.Sprintf("%s-%d-%d-%s", t.prefix, timestamp, count, randomHex)
}

func (t *TransactionIDGenerator) SetPrefix(prefix string) {
	t.prefix = prefix
}
