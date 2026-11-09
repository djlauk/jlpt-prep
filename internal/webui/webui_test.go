package webui

import (
	"io/fs"
	"testing"
)

// The production build must be embedded: run `npm --prefix web run build`.
func TestEmbeddedBuildHasIndex(t *testing.T) {
	data, err := fs.ReadFile(FS(), "index.html")
	if err != nil {
		t.Fatalf("index.html not embedded (build the frontend first): %v", err)
	}
	if len(data) == 0 {
		t.Fatal("index.html is empty")
	}
}
