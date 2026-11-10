package content

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
)

func decodeBase62(s string) ([16]byte, error) {
	var u [16]byte
	n := new(big.Int)
	base := big.NewInt(62)
	for _, c := range s {
		i := strings.IndexRune(base62Alphabet, c)
		if i < 0 {
			return u, fmt.Errorf("invalid base62 character %q", c)
		}
		n.Mul(n, base).Add(n, big.NewInt(int64(i)))
	}
	if n.BitLen() > 128 {
		return u, fmt.Errorf("value exceeds 128 bits")
	}
	n.FillBytes(u[:])
	return u, nil
}

func TestNewID(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		id, err := NewID()
		if err != nil {
			t.Fatal(err)
		}
		if len(id) != IDLength {
			t.Fatalf("len(%q) = %d, want %d", id, len(id), IDLength)
		}
		if !ValidID(id) {
			t.Fatalf("NewID() = %q is not a valid ID", id)
		}
		if seen[id] {
			t.Fatalf("duplicate id %q", id)
		}
		seen[id] = true
		u, err := decodeBase62(id)
		if err != nil {
			t.Fatal(err)
		}
		if u[6]>>4 != 4 {
			t.Errorf("%q: version nibble %x, want 4", id, u[6]>>4)
		}
		if u[8]>>6 != 2 {
			t.Errorf("%q: variant bits %b, want 10", id, u[8]>>6)
		}
	}
}

func TestEncodeBase62Bounds(t *testing.T) {
	var zero, max [16]byte
	for i := range max {
		max[i] = 0xff
	}
	if got := encodeBase62(zero); got != strings.Repeat("0", IDLength) {
		t.Errorf("zero = %q", got)
	}
	got := encodeBase62(max)
	if len(got) != IDLength {
		t.Errorf("max = %q, len %d", got, len(got))
	}
	back, err := decodeBase62(got)
	if err != nil || back != max {
		t.Errorf("round trip of max failed: %v", err)
	}
}
