package webui

import (
	"io/fs"
	"strings"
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

// index.html links favicon.svg; it must ship so browsers get no 404.
func TestEmbeddedBuildHasFavicon(t *testing.T) {
	index, err := fs.ReadFile(FS(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), `href="./favicon.svg"`) {
		t.Error("index.html does not link ./favicon.svg")
	}
	if _, err := fs.Stat(FS(), "favicon.svg"); err != nil {
		t.Errorf("favicon.svg not embedded: %v", err)
	}
}
