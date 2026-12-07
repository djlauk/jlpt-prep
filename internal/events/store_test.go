package events

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func validEvent() Event {
	return Event{
		V:        SchemaVersion,
		TS:       time.Date(2026, 11, 10, 9, 12, 3, 0, time.UTC),
		Session:  "sess0001",
		Mode:     "sprint",
		Feedback: "immediate",
		Question: "q-0001",
		Set:      "sample.yaml",
		Section:  "vocabulary",
		Format:   "choice",
		Result:   ResultWrong,
		MS:       8421,
		Chosen:   []int{3},
		Order:    []int{2, 4, 1, 3},
	}
}

func newLog(t *testing.T) (*Log, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), FileName)
	return NewLog(p), p
}

func TestValidate(t *testing.T) {
	group := "g-0001"
	bad := "../x"
	form, typed := "potential", "たべられる"
	cases := []struct {
		name   string
		modify func(*Event)
		ok     bool
	}{
		{"valid", func(*Event) {}, true},
		{"with group", func(e *Event) { e.Group = &group }, true},
		{"unknown without chosen", func(e *Event) { e.Result = ResultUnknown; e.Chosen = nil }, true},
		{"unanswered without chosen", func(e *Event) { e.Result = ResultUnanswered; e.Chosen = nil }, true},
		{"ordering", func(e *Event) { e.Format = "ordering"; e.Chosen = []int{1, 3, 2, 4} }, true},
		{"wrong version", func(e *Event) { e.V = 2 }, false},
		{"no ts", func(e *Event) { e.TS = time.Time{} }, false},
		{"bad session", func(e *Event) { e.Session = "" }, false},
		{"mini exam", func(e *Event) { e.Mode = "mini_exam"; e.Feedback = "end" }, true},
		{"bad mode", func(e *Event) { e.Mode = "exam" }, false},
		{"mini exam immediate", func(e *Event) { e.Mode = "mini_exam"; e.Feedback = "immediate" }, false},
		{"full exam", func(e *Event) { e.Mode = "full_exam"; e.Feedback = "end" }, true},
		{"full exam immediate", func(e *Event) { e.Mode = "full_exam"; e.Feedback = "immediate" }, false},
		{"bad feedback", func(e *Event) { e.Feedback = "never" }, false},
		{"bad question", func(e *Event) { e.Question = "a b" }, false},
		{"bad group", func(e *Event) { e.Group = &bad }, false},
		{"no set", func(e *Event) { e.Set = "" }, false},
		{"bad section", func(e *Event) { e.Section = "kanji" }, false},
		{"bad format", func(e *Event) { e.Format = "drag" }, false},
		{"bad result", func(e *Event) { e.Result = "skipped" }, false},
		{"negative ms", func(e *Event) { e.MS = -1 }, false},
		{"empty order", func(e *Event) { e.Order = nil }, false},
		{"order duplicate", func(e *Event) { e.Order = []int{1, 1, 2, 3} }, false},
		{"order out of range", func(e *Event) { e.Order = []int{0, 1, 2, 3} }, false},
		{"choice chosen missing", func(e *Event) { e.Chosen = nil }, false},
		{"choice chosen two", func(e *Event) { e.Chosen = []int{1, 2} }, false},
		{"choice chosen out of range", func(e *Event) { e.Chosen = []int{5} }, false},
		{"unknown with chosen", func(e *Event) { e.Result = ResultUnknown }, false},
		{"ordering chosen short", func(e *Event) { e.Format = "ordering"; e.Chosen = []int{1, 2} }, false},
		{"form outside conjugation", func(e *Event) { e.Form = &form }, false},
		{"typed outside conjugation", func(e *Event) { e.Typed = &typed }, false},
		{"hint outside conjugation", func(e *Event) { e.Hint = true }, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := validEvent()
			c.modify(&e)
			err := e.Validate()
			if c.ok && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !c.ok && err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func conjugationEvent() Event {
	form, typed := "potential", "たべれる"
	return Event{
		V: SchemaVersion, TS: time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC), Session: "sess0001",
		Mode: ModeConjugation, Feedback: "immediate", Question: "verb-0001", Set: "n5-verbs.yaml",
		Section: SectionConjugation, Format: FormatTyped, Result: ResultWrong, MS: 5000,
		Form: &form, Typed: &typed,
	}
}

func TestValidateConjugation(t *testing.T) {
	group, unknownForm, empty, adjForm, nakute := "g-0001", "future", "", "adj_sou", "nakute"
	cases := []struct {
		name   string
		modify func(*Event)
		ok     bool
	}{
		{"valid", func(*Event) {}, true},
		{"feedback end", func(e *Event) { e.Feedback = "end" }, true},
		{"unknown", func(e *Event) { e.Result = ResultUnknown; e.Typed = nil }, true},
		{"unanswered", func(e *Event) { e.Result = ResultUnanswered; e.Typed = nil }, true},
		{"hint", func(e *Event) { e.Hint = true }, true},
		{"hint and unknown", func(e *Event) { e.Hint = true; e.Result = ResultUnknown; e.Typed = nil }, true},
		{"unknown with typed", func(e *Event) { e.Result = ResultUnknown }, false},
		{"wrong without typed", func(e *Event) { e.Typed = nil }, false},
		{"empty typed", func(e *Event) { e.Typed = &empty }, false},
		{"no form", func(e *Event) { e.Form = nil }, false},
		{"unknown form", func(e *Event) { e.Form = &unknownForm }, false},
		{"adjective form", func(e *Event) { e.Form = &adjForm }, true},
		{"verb nakute", func(e *Event) { e.Form = &nakute }, true}, {"group", func(e *Event) { e.Group = &group }, false},
		{"section", func(e *Event) { e.Section = "grammar" }, false},
		{"format", func(e *Event) { e.Format = "choice" }, false},
		{"chosen", func(e *Event) { e.Chosen = []int{1} }, false},
		{"order", func(e *Event) { e.Order = []int{1} }, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := conjugationEvent()
			c.modify(&e)
			err := e.Validate()
			if c.ok && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !c.ok && err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestConjugationRoundTrip(t *testing.T) {
	log, path := newLog(t)
	a, b := validEvent(), conjugationEvent()
	if err := log.Append([]Event{a, b}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if strings.Contains(lines[0], `"form"`) || strings.Contains(lines[0], `"typed"`) {
		t.Errorf("question event carries conjugation fields: %s", lines[0])
	}
	if !strings.Contains(lines[1], `"form":"potential","typed":"たべれる"`) {
		t.Errorf("conjugation event: %s", lines[1])
	}
	got, err := log.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 2 || len(got.Problems) != 0 || *got.Events[1].Typed != "たべれる" {
		t.Fatalf("read back: %+v", got)
	}
}

func TestReadMissingFile(t *testing.T) {
	log, _ := newLog(t)
	res, err := log.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Events) != 0 || len(res.Problems) != 0 {
		t.Fatalf("want empty result, got %+v", res)
	}
}

func TestAppendAndRead(t *testing.T) {
	log, path := newLog(t)
	a, b := validEvent(), validEvent()
	b.Question = "q-0002"
	b.Result = ResultUnanswered
	b.Chosen = nil
	if err := log.Append([]Event{a, b}); err != nil {
		t.Fatal(err)
	}
	c := validEvent()
	c.Question = "q-0003"
	if err := log.Append([]Event{c}); err != nil {
		t.Fatal(err)
	}
	res, err := log.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", res.Problems)
	}
	got := []string{}
	for _, e := range res.Events {
		got = append(got, e.Question)
	}
	if strings.Join(got, ",") != "q-0001,q-0002,q-0003" {
		t.Fatalf("events = %v", got)
	}
	if !res.Events[0].TS.Equal(a.TS) || res.Events[0].Chosen[0] != 3 {
		t.Fatalf("round trip changed event: %+v", res.Events[0])
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("want 3 lines, got %d: %q", len(lines), data)
	}
	if !strings.Contains(lines[1], `"chosen":null`) || !strings.Contains(lines[1], `"group":null`) {
		t.Fatalf("null fields missing: %s", lines[1])
	}
}

func TestAppendRejectsInvalidBatch(t *testing.T) {
	log, path := newLog(t)
	bad := validEvent()
	bad.Result = "nope"
	err := log.Append([]Event{validEvent(), bad})
	var be *BatchError
	if !errors.As(err, &be) || be.Index != 1 {
		t.Fatalf("want BatchError at index 1, got %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("nothing should be written, stat err = %v", err)
	}
	if err := log.Append(nil); !errors.Is(err, ErrBatchSize) {
		t.Fatalf("empty batch: got %v", err)
	}
	if err := log.Append(make([]Event, MaxBatch+1)); !errors.Is(err, ErrBatchSize) {
		t.Fatalf("oversized batch: got %v", err)
	}
}

func TestReadSkipsCorruptLines(t *testing.T) {
	log, path := newLog(t)
	if err := log.Append([]Event{validEvent()}); err != nil {
		t.Fatal(err)
	}
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	goodLine := strings.TrimSuffix(string(good), "\n")
	content := string(utf8BOM) + goodLine + "\r\n" + // BOM and CRLF from an editor
		"{not json\n" +
		"\n" + // blank: ignored, not reported
		`{"v":1,"extra":true}` + "\n" +
		strings.Replace(goodLine, `"result":"wrong"`, `"result":"meh"`, 1) + "\n" +
		goodLine + ` {}` + "\n" +
		goodLine + "\n" +
		`{"v":1,"ts":"2026-11-10T09` // partial last line, no newline
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := log.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Events) != 2 {
		t.Fatalf("want 2 valid events, got %d", len(res.Events))
	}
	wantLines := []int{2, 4, 5, 6, 8}
	if len(res.Problems) != len(wantLines) {
		t.Fatalf("problems = %v", res.Problems)
	}
	for i, p := range res.Problems {
		if p.Line != wantLines[i] || p.File != ProblemFile || p.Message == "" {
			t.Errorf("problem %d = %+v, want line %d", i, p, wantLines[i])
		}
	}

	// Appending after a partial line starts a new line; the partial line
	// stays as it is (append-only) and is still reported.
	next := validEvent()
	next.Question = "q-after"
	if err := log.Append([]Event{next}); err != nil {
		t.Fatal(err)
	}
	res, err = log.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Events) != 3 || res.Events[2].Question != "q-after" {
		t.Fatalf("event after partial line not read: %+v", res.Events)
	}
	if last := res.Problems[len(res.Problems)-1]; last.Line != 8 {
		t.Fatalf("partial line not reported: %v", res.Problems)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(after), content) {
		t.Fatal("existing content was changed")
	}
}

func TestConcurrentAppends(t *testing.T) {
	log, _ := newLog(t)
	const writers, perBatch = 20, 5
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for range writers {
		wg.Go(func() {
			batch := make([]Event, perBatch)
			for i := range batch {
				batch[i] = validEvent()
			}
			errs <- log.Append(batch)
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	res, err := log.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Events) != writers*perBatch || len(res.Problems) != 0 {
		t.Fatalf("events=%d problems=%v", len(res.Events), res.Problems)
	}
}
