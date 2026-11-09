package datadir

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEnsureCreatesLayout(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "data")
	if err := Ensure(dir); err != nil {
		t.Fatal(err)
	}
	for _, sub := range Subdirs {
		info, err := os.Stat(filepath.Join(dir, sub))
		if err != nil {
			t.Fatalf("%s: %v", sub, err)
		}
		if !info.IsDir() {
			t.Errorf("%s is not a directory", sub)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(Subdirs) {
		t.Errorf("unexpected entries left behind: %v", entries)
	}
}

func TestEnsureKeepsExistingContent(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, Sets, "week-1.yaml")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(file)
	if err != nil || string(got) != "keep" {
		t.Errorf("content changed: %q, %v", got, err)
	}
}

func TestEnsurePathIsFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	err := Ensure(file)
	if err == nil || !strings.Contains(err.Error(), "cannot create data directory") {
		t.Errorf("err = %v", err)
	}
}

func TestEnsureReadOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permission bits are not enforced on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores permission bits")
	}
	dir := t.TempDir()
	for _, sub := range Subdirs {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	err := Ensure(dir)
	if err == nil || !strings.Contains(err.Error(), "not writable") {
		t.Errorf("err = %v", err)
	}
}
