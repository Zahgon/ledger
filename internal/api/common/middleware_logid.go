package common

import (
	"math/rand"
	"net/http"
	"sync"
	"time"
)

var (
	r  *rand.Rand
	mu sync.Mutex
)

func init() {
	r = rand.New(rand.NewSource(time.Now().UnixNano()))
}

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func randomTraceID(n int) string { _ = "STUB: not implemented"; return "" }

func LogID() func(handler http.Handler) http.Handler { _ = "STUB: not implemented"; return nil }
