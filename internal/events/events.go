// Package events stores answer events in progress/events.jsonl.
//
// The file is append-only: one JSON object per line, never rewritten.
// Corrupt lines are skipped and reported when reading. The schema is
// documented in docs/developers.md.
package events

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// SchemaVersion is the value of v written into every line.
const SchemaVersion = 1

// FileName is the events file inside the progress folder.
const FileName = "events.jsonl"

// Results.
const (
	ResultCorrect    = "correct"
	ResultWrong      = "wrong"
	ResultUnknown    = "unknown"
	ResultUnanswered = "unanswered"
)

// Results lists all results.
var Results = []string{ResultCorrect, ResultWrong, ResultUnknown, ResultUnanswered}

// ModeConjugation is the conjugation drill. Its events use a verb or
// adjective ID as question and carry Form, Typed, and Hint instead of Chosen
// and Order. Adjective form keys start with adj_.
const ModeConjugation = "conjugation"

// Section and format of conjugation events.
const (
	SectionConjugation = "conjugation"
	FormatTyped        = "typed"
)

// Modes lists the session modes that write events.
var Modes = []string{"sprint", "mini_exam", "full_exam", ModeConjugation}

// Feedbacks lists the feedback modes of a session.
var Feedbacks = []string{"immediate", "end"}

// Event is the result of one question in one session.
type Event struct {
	V        int       `json:"v"`
	TS       time.Time `json:"ts"`
	Session  string    `json:"session"`
	Mode     string    `json:"mode"`
	Feedback string    `json:"feedback"`
	Question string    `json:"question"`
	Group    *string   `json:"group"` // nil for single questions
	Set      string    `json:"set"`
	Section  string    `json:"section"`
	Format   string    `json:"format"`
	Result   string    `json:"result"`
	MS       int64     `json:"ms"` // time on screen, summed over visits
	// Chosen holds 1-based indices into the original options (choice, one
	// entry) or tokens (ordering, the built sequence). nil for unknown and
	// unanswered.
	Chosen []int `json:"chosen"`
	// Order is the display order as 1-based indices into the original
	// options or tokens.
	Order []int `json:"order"`
	// Form is the conjugation form key (conjugation only).
	Form *string `json:"form,omitempty"`
	// Typed is the normalized input (conjugation only); nil for unknown and
	// unanswered.
	Typed *string `json:"typed,omitempty"`
	// Hint is true when the form's pattern was shown before answering
	// (conjugation only).
	Hint bool `json:"hint,omitempty"`
}

// Validate checks one event. It does not check the answer against the
// question: questions may change or disappear after the event was written.
func (e *Event) Validate() error {
	var errs []error
	bad := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if e.V != SchemaVersion {
		bad("unsupported schema version v=%d (expected %d)", e.V, SchemaVersion)
	}
	if e.TS.IsZero() {
		bad("missing ts")
	}
	if !content.ValidID(e.Session) {
		bad("invalid session %q", e.Session)
	}
	if !slices.Contains(Modes, e.Mode) {
		bad("unknown mode %q", e.Mode)
	}
	if !slices.Contains(Feedbacks, e.Feedback) {
		bad("unknown feedback %q", e.Feedback)
	}
	if e.Mode != "sprint" && e.Mode != ModeConjugation && e.Feedback != "end" {
		bad("mode %s needs feedback end, got %q", e.Mode, e.Feedback)
	}
	if !content.ValidID(e.Question) {
		bad("invalid question %q", e.Question)
	}
	if e.Set == "" {
		bad("missing set")
	}
	if !slices.Contains(Results, e.Result) {
		bad("unknown result %q", e.Result)
	}
	if e.MS < 0 {
		bad("negative ms")
	}
	if e.Mode == ModeConjugation {
		errs = append(errs, e.validateConjugation())
		return errors.Join(errs...)
	}
	if e.Group != nil && !content.ValidID(*e.Group) {
		bad("invalid group %q", *e.Group)
	}
	if !slices.Contains(content.Sections, e.Section) {
		bad("unknown section %q", e.Section)
	}
	if e.Format != content.FormatChoice && e.Format != content.FormatOrdering {
		bad("unknown format %q", e.Format)
	}
	if !isPermutation(e.Order) {
		bad("order must list 1..n once each")
	}
	if e.Form != nil || e.Typed != nil || e.Hint {
		bad("form, typed, and hint are only for mode %s", ModeConjugation)
	}
	errs = append(errs, e.validateChosen())
	return errors.Join(errs...)
}

func (e *Event) validateConjugation() error {
	var errs []error
	bad := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }
	if e.Group != nil {
		bad("group must be null for mode %s", ModeConjugation)
	}
	if e.Section != SectionConjugation {
		bad("mode %s needs section %s, got %q", ModeConjugation, SectionConjugation, e.Section)
	}
	if e.Format != FormatTyped {
		bad("mode %s needs format %s, got %q", ModeConjugation, FormatTyped, e.Format)
	}
	if e.Chosen != nil || e.Order != nil {
		bad("chosen and order must be null for mode %s", ModeConjugation)
	}
	if e.Form == nil || !slices.Contains(content.VerbForms, *e.Form) && !slices.Contains(content.AdjectiveForms, *e.Form) {
		bad("missing or unknown form")
	}
	answered := e.Result == ResultCorrect || e.Result == ResultWrong
	switch {
	case answered && (e.Typed == nil || *e.Typed == ""):
		bad("typed must be set for result %q", e.Result)
	case !answered && e.Typed != nil:
		bad("typed must be null for result %q", e.Result)
	case e.Typed != nil && len(*e.Typed) > 200:
		bad("typed is too long")
	}
	return errors.Join(errs...)
}

func (e *Event) validateChosen() error {
	answered := e.Result == ResultCorrect || e.Result == ResultWrong
	switch {
	case !answered && e.Chosen != nil:
		return fmt.Errorf("chosen must be null for result %q", e.Result)
	case !answered:
		return nil
	case e.Format == content.FormatChoice:
		if len(e.Chosen) != 1 || e.Chosen[0] < 1 || e.Chosen[0] > len(e.Order) {
			return errors.New("chosen must be one option index within order")
		}
	case e.Format == content.FormatOrdering:
		if len(e.Chosen) != len(e.Order) || !isPermutation(e.Chosen) {
			return errors.New("chosen must use every token index once")
		}
	}
	return nil
}

// isPermutation reports whether s holds 1..len(s), each once. Empty is false.
func isPermutation(s []int) bool {
	if len(s) == 0 {
		return false
	}
	seen := make([]bool, len(s)+1)
	for _, v := range s {
		if v < 1 || v > len(s) || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}
