package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/djlauk/jlpt-prep/internal/content"
)

func TestRunNewID(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runNewID([]string{"-n", "5"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	lines := strings.Fields(out.String())
	if len(lines) != 5 {
		t.Fatalf("got %d IDs, want 5", len(lines))
	}
	for _, id := range lines {
		if len(id) != content.IDLength || !content.ValidID(id) {
			t.Errorf("bad id %q", id)
		}
	}
}

func TestRunNewIDInvalid(t *testing.T) {
	for _, args := range [][]string{{"-n", "0"}, {"-n", "1001"}, {"extra"}, {"-x"}} {
		var out, errOut bytes.Buffer
		if code := runNewID(args, &out, &errOut); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
		if out.Len() != 0 {
			t.Errorf("%v: printed IDs on error", args)
		}
	}
}
