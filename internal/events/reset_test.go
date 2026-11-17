package events

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRawIsTheFile(t *testing.T) {
	l, p := newLog(t)
	if data, err := l.Raw(); err != nil || len(data) != 0 {
		t.Fatalf("missing file: %q, %v", data, err)
	}
	if err := l.Append([]Event{validEvent(), validEvent()}); err != nil {
		t.Fatal(err)
	}
	// A corrupt line is exported too: the export is the file, byte for byte.
	f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("{broken\n")
	f.Close()
	want, _ := os.ReadFile(p)
	got, err := l.Raw()
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("raw differs: %v", err)
	}
}

func TestResetMovesFileToBackups(t *testing.T) {
	l, p := newLog(t)
	backups := filepath.Join(t.TempDir(), "backups")
	now := time.Date(2026, 11, 17, 8, 30, 0, 0, time.FixedZone("CET", 3600))

	if name, err := l.Reset(backups, now); err != nil || name != "" {
		t.Fatalf("reset without file: %q, %v", name, err)
	}
	if err := l.Append([]Event{validEvent()}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(p)
	name, err := l.Reset(backups, now)
	if err != nil || name != "20261117-073000-events.jsonl" {
		t.Fatalf("reset: %q, %v", name, err)
	}
	if got, _ := os.ReadFile(filepath.Join(backups, name)); !bytes.Equal(got, before) {
		t.Fatal("backup differs from the events file")
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("events file still there")
	}
	if res, err := l.Read(); err != nil || len(res.Events) != 0 {
		t.Fatalf("after reset: %d events, %v", len(res.Events), err)
	}

	// A second reset in the same second keeps the first backup.
	if err := l.Append([]Event{validEvent()}); err != nil {
		t.Fatal(err)
	}
	name2, err := l.Reset(backups, now)
	if err != nil || name2 != "20261117-073000-2-events.jsonl" {
		t.Fatalf("second reset: %q, %v", name2, err)
	}
	if _, err := os.Stat(filepath.Join(backups, name)); err != nil {
		t.Fatal("first backup gone")
	}
	// Appending after a reset starts a new file.
	if err := l.Append([]Event{validEvent()}); err != nil {
		t.Fatal(err)
	}
}
