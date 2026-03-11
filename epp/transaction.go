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
	rand.Read(randomBytes)
	randomHex := hex.EncodeToString(randomBytes)

	return fmt.Sprintf("%s-%d-%d-%s", t.prefix, timestamp, count, randomHex)
}

func (t *TransactionIDGenerator) SetPrefix(prefix string) {
	t.prefix = prefix
}
