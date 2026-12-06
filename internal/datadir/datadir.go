// Package datadir prepares the data directory layout.
package datadir

import (
	"fmt"
	"os"
	"path/filepath"
)

// Subdirectories created inside the data directory.
const (
	Sets       = "sets"
	Media      = "media"
	Exams      = "exams"
	Verbs      = "verbs"
	Adjectives = "adjectives"
	Progress   = "progress"
	Backups    = "backups"
)

// Subdirs lists all subdirectories in creation order.
var Subdirs = []string{Sets, Media, Exams, Verbs, Adjectives, Progress, Backups}

// Ensure creates dir and its subdirectories if missing and checks that dir is
// writable. Existing content is never touched.
func Ensure(dir string) error {
	for _, sub := range append([]string{""}, Subdirs...) {
		p := filepath.Join(dir, sub)
		if err := os.MkdirAll(p, 0o755); err != nil {
			return fmt.Errorf("cannot create data directory %s: %w", p, err)
		}
	}
	if err := checkWritable(dir); err != nil {
		return fmt.Errorf("data directory %s is not writable: %w", dir, err)
	}
	return nil
}

// checkWritable creates and removes a temporary file. Directory permission
// bits are unreliable on Windows, so an actual write is the only safe test.
func checkWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".write-test-*")
	if err != nil {
		return err
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return err
	}
	return os.Remove(name)
}
