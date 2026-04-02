package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"testing"
)

var (
	base = generateKey(1 << 32)
	s1   = base
	s2   = base
)

func BenchmarkCompareString(b *testing.B) {
	for b.Loop() {
		_ = string(s1) == string(s2)
	}
}

func BenchmarkCompareConstantTime(b *testing.B) {
	for b.Loop() {
		h1 := sha256.Sum256(s1)
		h2 := sha256.Sum256(s2)
		b1, b2 := h1[:], h2[:]

		subtle.ConstantTimeCompare(b1, b2)
	}
}

func generateKey(n int) []byte {
	var b bytes.Buffer
	for range n {
		b.WriteRune('a')
	}
	return b.Bytes()
}
