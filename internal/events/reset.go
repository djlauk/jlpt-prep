package events

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Raw returns the events file as it is (export). A missing file is empty.
func (l *Log) Raw() ([]byte, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	data, err := os.ReadFile(l.path)
	if errors.Is(err, fs.ErrNotExist) {
		return []byte{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read events file: %w", err)
	}
	return data, nil
}

// Reset moves the events file into backupsDir as <UTC time>-events.jsonl,
// so progress starts empty and nothing is deleted. It returns the backup
// file name, or "" when there was no file.
func (l *Log) Reset(backupsDir string, now time.Time) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := os.Stat(l.path); errors.Is(err, fs.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", fmt.Errorf("events file: %w", err)
	}
	if err := os.MkdirAll(backupsDir, 0o755); err != nil {
		return "", fmt.Errorf("backups folder: %w", err)
	}
	stamp := now.UTC().Format("20060102-150405")
	name := stamp + "-" + FileName
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(backupsDir, name)); errors.Is(err, fs.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("%s-%d-%s", stamp, i, FileName)
	}
	if err := os.Rename(l.path, filepath.Join(backupsDir, name)); err != nil {
		return "", fmt.Errorf("move events file to backups: %w", err)
	}
	return name, nil
}
