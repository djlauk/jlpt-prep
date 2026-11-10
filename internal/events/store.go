package events

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"sync"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// MaxBatch is the largest number of events one Append accepts.
const MaxBatch = 1000

// ProblemFile names the events file in problems, relative to the data directory.
const ProblemFile = "progress/" + FileName

// Log is the events file. Safe for concurrent use within one process.
type Log struct {
	path string
	mu   sync.Mutex
}

// NewLog returns a Log for the file at path. The file is created on the
// first Append.
func NewLog(path string) *Log { return &Log{path: path} }

// ReadResult holds the valid events and the skipped lines.
type ReadResult struct {
	Events   []Event           `json:"events"`
	Problems []content.Problem `json:"problems"`
}

// BatchError reports invalid events in an Append batch. Nothing was written.
type BatchError struct {
	Index int // 0-based position in the batch
	Err   error
}

func (e *BatchError) Error() string { return fmt.Sprintf("event %d: %v", e.Index, e.Err) }

func (e *BatchError) Unwrap() error { return e.Err }

// ErrBatchSize is returned for empty or oversized batches.
var ErrBatchSize = fmt.Errorf("batch must hold 1 to %d events", MaxBatch)

// Append validates all events and writes them in one write call. Either all
// events of the batch are written or none (except for a crash mid-write,
// which can leave one partial last line; Read skips it and the next Append
// starts on a new line).
func (l *Log) Append(batch []Event) error {
	if len(batch) == 0 || len(batch) > MaxBatch {
		return ErrBatchSize
	}
	var buf bytes.Buffer
	for i := range batch {
		if err := batch[i].Validate(); err != nil {
			return &BatchError{Index: i, Err: err}
		}
		line, err := json.Marshal(&batch[i])
		if err != nil {
			return &BatchError{Index: i, Err: err}
		}
		buf.Write(line)
		buf.WriteByte('\n')
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := os.OpenFile(l.path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open events file: %w", err)
	}
	defer f.Close()
	needsNewline, err := missingFinalNewline(f)
	if err != nil {
		return fmt.Errorf("check events file: %w", err)
	}
	data := buf.Bytes()
	if needsNewline {
		data = append([]byte{'\n'}, data...)
	}
	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("write events file: %w", err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync events file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close events file: %w", err)
	}
	return nil
}

// missingFinalNewline reports whether f is non-empty and does not end in
// '\n', for example after a crash mid-write.
func missingFinalNewline(f *os.File) (bool, error) {
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return false, err
	}
	last := make([]byte, 1)
	if _, err := f.ReadAt(last, info.Size()-1); err != nil {
		return false, err
	}
	return last[0] != '\n', nil
}

// Read returns all valid events in file order. Corrupt lines are skipped
// and reported with their line number. A missing file is empty. The file
// is never changed.
func (l *Log) Read() (ReadResult, error) {
	res := ReadResult{Events: []Event{}, Problems: []content.Problem{}}
	f, err := os.Open(l.path)
	if errors.Is(err, fs.ErrNotExist) {
		return res, nil
	}
	if err != nil {
		return res, fmt.Errorf("open events file: %w", err)
	}
	defer f.Close()

	r := bufio.NewReader(f)
	for lineNo := 1; ; lineNo++ {
		raw, err := r.ReadBytes('\n')
		if len(raw) > 0 {
			if lineNo == 1 {
				raw = bytes.TrimPrefix(raw, utf8BOM)
			}
			if ev, msg, ok := parseLine(raw); ok {
				res.Events = append(res.Events, ev)
			} else if msg != "" {
				res.Problems = append(res.Problems, content.Problem{File: ProblemFile, Line: lineNo, Message: msg})
			}
		}
		if errors.Is(err, io.EOF) {
			return res, nil
		}
		if err != nil {
			return res, fmt.Errorf("read events file: %w", err)
		}
	}
}

// parseLine decodes one line. Blank lines give ok=false with no message.
func parseLine(raw []byte) (Event, string, bool) {
	line := bytes.TrimSpace(raw)
	if len(line) == 0 {
		return Event{}, "", false
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.DisallowUnknownFields()
	var ev Event
	if err := dec.Decode(&ev); err != nil {
		return Event{}, "invalid JSON: " + err.Error(), false
	}
	if dec.More() {
		return Event{}, "invalid JSON: more than one value on the line", false
	}
	if err := ev.Validate(); err != nil {
		return Event{}, strings.ReplaceAll(err.Error(), "\n", "; "), false
	}
	return ev, "", true
}

// utf8BOM is stripped from the first line (files saved by some editors).
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}
