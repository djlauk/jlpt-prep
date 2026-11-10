package content

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestLoadBrokenTestdata(t *testing.T) {
	dir := filepath.Join("testdata", "broken")
	lib := Load(filepath.Join(dir, "sets"), filepath.Join(dir, "media"))

	var setIDs []string
	for _, s := range lib.Sets {
		setIDs = append(setIDs, s.ID)
	}
	if got := strings.Join(setIDs, ","); got != "a-valid.yaml,b-mixed.yml" {
		t.Errorf("sets = %s", got)
	}
	if got := strings.Join(ids(lib.Set("a-valid.yaml")), ","); got != "valid-q1,valid-g1,valid-q2" {
		t.Errorf("a-valid ids = %s", got)
	}
	if got := strings.Join(ids(lib.Set("b-mixed.yml")), ","); got != "mixed-ok" {
		t.Errorf("b-mixed ids = %s", got)
	}

	want := []struct {
		file string
		line int
		msg  string
	}{
		{"b-mixed.yml", 11, `duplicate id "valid-q1" (first used in a-valid.yaml line 7)`},
		{"b-mixed.yml", 17, "needs 3 or 4 options, has 5"},
		{"b-mixed.yml", 23, `unknown language code "jp"`},
		{"b-mixed.yml", 28, `image file "missing.png" not found`},
		{"c-syntax.yaml", 0, "YAML syntax error"},
	}
	for _, w := range want {
		found := false
		for _, p := range lib.Problems {
			if p.File == w.file && (w.line == 0 || p.Line == w.line) && strings.Contains(p.Message, w.msg) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing problem %s:%d %q", w.file, w.line, w.msg)
		}
	}
	if len(lib.Problems) != len(want) {
		t.Errorf("got %d problems, want %d", len(lib.Problems), len(want))
		for _, p := range lib.Problems {
			t.Logf("  %s", p)
		}
	}
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func choiceQ(id string) string {
	return "  - id: " + id + "\n    prompt: x\n    options: [a, b, c]\n    answer: 1\n"
}

func TestLoadDuplicateIDs(t *testing.T) {
	dir := t.TempDir()
	set := header + "section: reading\n"
	writeFiles(t, dir, map[string]string{
		// Within one file a group before a question still wins by position.
		"sets/1.yaml": set + `groups:
  - id: shared
    text: x
    questions:
      - id: g-q1
        prompt: x
        options: [a, b, c]
        answer: 1
questions:
` + choiceQ("shared") + choiceQ("only-1"),
		// A group whose only question is a duplicate is dropped.
		"sets/2.yaml": set + `groups:
  - id: grp-2
    text: x
    questions:
      - id: only-1
        prompt: x
        options: [a, b, c]
        answer: 1
questions:
` + choiceQ("g-q1") + choiceQ("only-2"),
		"media/.keep": "",
	})
	lib := Load(filepath.Join(dir, "sets"), filepath.Join(dir, "media"))
	if got := strings.Join(ids(lib.Set("1.yaml")), ","); got != "only-1,shared,g-q1" {
		t.Errorf("1.yaml ids = %s; problems %v", got, lib.Problems)
	}
	if got := strings.Join(ids(lib.Set("2.yaml")), ","); got != "only-2" {
		t.Errorf("2.yaml ids = %s; problems %v", got, lib.Problems)
	}
	if len(lib.Problems) != 3 {
		t.Errorf("problems = %d, want 3 duplicates: %v", len(lib.Problems), lib.Problems)
	}
	for _, p := range lib.Problems {
		if !strings.Contains(p.Message, "duplicate id") {
			t.Errorf("unexpected problem %s", p)
		}
	}
}

func TestLoadIgnoresNonSetFiles(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"sets/a.YAML":           header + "section: grammar\nquestions:\n" + choiceQ("q-a"),
		"sets/.hidden.yaml":     "broken: [",
		"sets/readme.txt":       "broken: [",
		"sets/sub/nested.yaml":  "broken: [",
		"media/placeholder.txt": "",
	})
	lib := Load(filepath.Join(dir, "sets"), filepath.Join(dir, "media"))
	if len(lib.Problems) != 0 {
		t.Errorf("problems: %v", lib.Problems)
	}
	if len(lib.Sets) != 1 || lib.Sets[0].ID != "a.YAML" {
		t.Errorf("sets = %v", lib.Sets)
	}
}

func TestLoadMissingSetsDir(t *testing.T) {
	dir := t.TempDir()
	lib := Load(filepath.Join(dir, "nope"), dir)
	if len(lib.Sets) != 0 || len(lib.Problems) != 1 || lib.Problems[0].File != "sets/" {
		t.Errorf("lib = %+v", lib)
	}
}

func TestLoadFileTooLarge(t *testing.T) {
	dir := t.TempDir()
	big := make([]byte, MaxSetFileSize+1)
	writeFiles(t, dir, map[string]string{"sets/big.yaml": string(big)})
	lib := Load(filepath.Join(dir, "sets"), dir)
	if len(lib.Problems) != 1 || !strings.Contains(lib.Problems[0].Message, "too large") {
		t.Errorf("problems = %v", lib.Problems)
	}
}

func TestLoadDoesNotModifyFiles(t *testing.T) {
	dir := t.TempDir()
	body := "schema: 1\ntitle: [broken\n"
	writeFiles(t, dir, map[string]string{"sets/x.yaml": body})
	Load(filepath.Join(dir, "sets"), dir)
	got, err := os.ReadFile(filepath.Join(dir, "sets", "x.yaml"))
	if err != nil || string(got) != body {
		t.Errorf("file changed: %q, %v", got, err)
	}
}

func TestStoreReload(t *testing.T) {
	dir := t.TempDir()
	sets := filepath.Join(dir, "sets")
	writeFiles(t, dir, map[string]string{"sets/a.yaml": header + "section: grammar\nquestions:\n" + choiceQ("q-a")})
	st := NewStore(sets, dir)
	if n := len(st.Library().Sets); n != 1 {
		t.Fatalf("sets = %d", n)
	}
	writeFiles(t, dir, map[string]string{"sets/b.yaml": header + "section: grammar\nquestions:\n" + choiceQ("q-b")})
	if n := len(st.Library().Sets); n != 1 {
		t.Errorf("library changed without reload")
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { _ = st.Library() })
	}
	lib := st.Reload()
	wg.Wait()
	if len(lib.Sets) != 2 || st.Library() != lib {
		t.Errorf("after reload: %d sets", len(lib.Sets))
	}
}
