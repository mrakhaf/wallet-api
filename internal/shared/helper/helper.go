package helper

import (
	"fmt"
	"sync/atomic"
	"time"
)

var counter uint64 = 0

func GenerateAccountNumber(bankCode, branchCode string) string {
	ts := time.Now().Unix() % 10000000 // 7 digit

	// counter 6 digit (thread-safe)
	c := atomic.AddUint64(&counter, 1) % 1000000

	return fmt.Sprintf("%s%s%07d%06d", bankCode, branchCode, ts, c)
}
