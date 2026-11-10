package content

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

const (
	base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// IDLength is the length of generated IDs. 62^22 > 2^128, so every
	// UUID fits.
	IDLength = 22
)

// NewID returns a random UUIDv4 encoded in base62, left-padded with '0' to
// IDLength characters.
func NewID() (string, error) {
	var u [16]byte
	if _, err := rand.Read(u[:]); err != nil {
		return "", fmt.Errorf("generate id: %w", err)
	}
	u[6] = u[6]&0x0f | 0x40 // version 4
	u[8] = u[8]&0x3f | 0x80 // RFC 4122 variant
	return encodeBase62(u), nil
}

func encodeBase62(u [16]byte) string {
	n := new(big.Int).SetBytes(u[:])
	base := big.NewInt(62)
	mod := new(big.Int)
	var b []byte
	for n.Sign() > 0 {
		n.DivMod(n, base, mod)
		b = append(b, base62Alphabet[mod.Int64()])
	}
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return strings.Repeat("0", IDLength-len(b)) + string(b)
}
