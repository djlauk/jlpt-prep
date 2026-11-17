package editor

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/djlauk/jlpt-prep/internal/content"
)

type fixture struct {
	dir   string
	ed    *Editor
	store *content.Store
}

func (f fixture) sets() string    { return filepath.Join(f.dir, "sets") }
func (f fixture) media() string   { return filepath.Join(f.dir, "media") }
func (f fixture) backups() string { return filepath.Join(f.dir, "backups") }

func (f fixture) file(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.sets(), name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (f fixture) rev(t *testing.T, name string) string {
	t.Helper()
	rs, err := f.ed.Set(name)
	if err != nil {
		t.Fatal(err)
	}
	return rs.Revision
}

// newFixture copies the sample data into a temporary data directory and
// adds the given extra set files.
func newFixture(t *testing.T, extra map[string]string) fixture {
	t.Helper()
	dir := t.TempDir()
	f := fixture{dir: dir}
	for _, d := range []string{f.sets(), f.media(), f.backups()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(f.sets(), "sample-n4.yaml"), readSample(t), 0o644); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join("..", "..", "data", "media")
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(f.media(), e.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range extra {
		if err := os.WriteFile(filepath.Join(f.sets(), name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f.store = content.NewStore(f.sets(), f.media())
	f.ed = New(Options{SetsDir: f.sets(), MediaDir: f.media(), BackupsDir: f.backups(), Store: f.store,
		Now: func() time.Time { return time.Date(2026, 11, 17, 8, 30, 0, 0, time.UTC) }})
	return f
}

const sampleQ = "3hv31Hz3sovfLMzlIuUmX1" // vocabulary, newspaper question
const sampleGroup = "3cbhl0o1aBx860d4EFtuGr"

func findQuestion(lib *content.Library, id string) *content.Question {
	for _, s := range lib.Sets {
		for i := range s.Questions {
			if s.Questions[i].ID == id {
				return &s.Questions[i]
			}
		}
		for _, g := range s.Groups {
			for i := range g.Questions {
				if g.Questions[i].ID == id {
					return &g.Questions[i]
				}
			}
		}
	}
	return nil
}

func TestSetDescribesSample(t *testing.T) {
	f := newFixture(t, nil)
	rs, err := f.ed.Set("sample-n4.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !rs.Editable || rs.Revision == "" || len(rs.Problems) != 0 {
		t.Fatalf("set: editable=%v rev=%q problems=%v", rs.Editable, rs.Revision, rs.Problems)
	}
	var header map[string]any
	if err := json.Unmarshal(rs.Header, &header); err != nil {
		t.Fatal(err)
	}
	if header["title"] != "Sample set N4" || header["schema"] != float64(1) || header["questions"] != nil {
		t.Fatalf("header = %v", header)
	}
	if len(rs.Questions) == 0 || len(rs.Groups) != 2 || len(rs.Groups[0].Questions) != 3 {
		t.Fatalf("items: %d questions, %d groups", len(rs.Questions), len(rs.Groups))
	}
	if strings.Contains(string(rs.Groups[0].Data), `"questions"`) {
		t.Fatalf("group data includes its questions: %s", rs.Groups[0].Data)
	}
	// Raw values: no defaults applied (the group question has no section).
	if strings.Contains(string(rs.Groups[0].Questions[0].Data), "section") {
		t.Fatalf("raw group question has a section: %s", rs.Groups[0].Questions[0].Data)
	}
}

func TestSetNotFoundAndBadNames(t *testing.T) {
	f := newFixture(t, nil)
	if _, err := f.ed.Set("nope.yaml"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing set: err = %v", err)
	}
	for _, name := range []string{"../secret.yaml", `..\secret.yaml`, "/etc/x.yaml", "C:x.yaml", "a/b.yaml",
		".hidden.yaml", "x.txt", "x..yaml", "", "x.yaml/"} {
		var bad *BadRequestError
		if _, err := f.ed.Set(name); !errors.As(err, &bad) {
			t.Errorf("Set(%q): err = %v, want BadRequestError", name, err)
		}
	}
}

func TestUpdateItemChangesOnlyThatItem(t *testing.T) {
	f := newFixture(t, nil)
	before := f.file(t, "sample-n4.yaml")
	body := `{"section":"vocabulary","prompt":"毎朝[まいあさ]、新聞[しんぶん]を＿＿＿！",` +
		`"options":["よみます","ききます","みせます","かきます"],"answer":1,` +
		`"explanation":{"en":"新聞を読む: to read a newspaper. 聞く is for listening, even though 新聞 contains 聞.",` +
		`"de":"新聞を読む: Zeitung lesen. 聞く heißt hören, auch wenn 新聞 das Zeichen 聞 enthält."},"tags":["context"]}`
	rs, err := f.ed.UpdateItem("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), sampleQ, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	after := f.file(t, "sample-n4.yaml")
	want := strings.Replace(before, "新聞[しんぶん]を＿＿＿。", "新聞[しんぶん]を＿＿＿！", 1)
	if after != want {
		t.Fatalf("file changed beyond the prompt:\n%s", diffLines(want, after))
	}
	if rs.Revision == f.rev(t, "sample-n4.yaml") && rs.Revision == "" {
		t.Fatal("no revision")
	}
	// The library was reloaded.
	if q := findQuestion(f.store.Library(), sampleQ); q == nil || !strings.HasSuffix(q.Prompt, "！") {
		t.Fatalf("library not reloaded: %+v", q)
	}
}

func TestUpdateItemRemovesMissingFields(t *testing.T) {
	f := newFixture(t, nil)
	body := `{"section":"vocabulary","prompt":"x","options":["a","b","c"],"answer":2}`
	if _, err := f.ed.UpdateItem("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), sampleQ, []byte(body)); err != nil {
		t.Fatal(err)
	}
	q := findQuestion(f.store.Library(), sampleQ)
	if q == nil || len(q.Explanation) != 0 || len(q.Tags) != 0 || q.Answer != 2 {
		t.Fatalf("question = %+v", q)
	}
}

func TestUpdateItemRejectsInvalid(t *testing.T) {
	f := newFixture(t, nil)
	before := f.file(t, "sample-n4.yaml")
	rev := f.rev(t, "sample-n4.yaml")
	for name, body := range map[string]string{
		"answer out of range": `{"section":"vocabulary","prompt":"x","options":["a","b","c"],"answer":4}`,
		"bad furigana":        `{"section":"vocabulary","prompt":"かな[かな]","options":["a","b","c"],"answer":1}`,
		"language jp":         `{"section":"vocabulary","prompt":"x","options":["a","b","c"],"answer":1,"explanation":{"jp":"x"}}`,
		"missing media":       `{"section":"vocabulary","prompt":"x","options":["a","b","c"],"answer":1,"image":{"file":"nope.png"}}`,
	} {
		var ve *ValidationError
		if _, err := f.ed.UpdateItem("sample-n4.yaml", rev, sampleQ, []byte(body)); !errors.As(err, &ve) || len(ve.Problems) == 0 {
			t.Errorf("%s: err = %v, want ValidationError", name, err)
		}
	}
	for name, body := range map[string]string{
		"not JSON":       `section: vocabulary`,
		"not an object":  `["x"]`,
		"unknown field":  `{"anwser":1}`,
		"other id":       `{"id":"otherId0000","prompt":"x"}`,
		"questions":      `{"questions":[]}`,
		"duplicate keys": `{"prompt":"a","prompt":"b"}`,
	} {
		var bad *BadRequestError
		_, err := f.ed.UpdateItem("sample-n4.yaml", rev, sampleQ, []byte(body))
		if !errors.As(err, &bad) {
			t.Errorf("%s: err = %v, want BadRequestError", name, err)
		}
	}
	if after := f.file(t, "sample-n4.yaml"); after != before {
		t.Fatal("rejected changes were written")
	}
}

func TestStaleRevisionConflicts(t *testing.T) {
	f := newFixture(t, nil)
	rev := f.rev(t, "sample-n4.yaml")
	// Someone edits the file by hand in the meantime.
	p := filepath.Join(f.sets(), "sample-n4.yaml")
	if err := os.WriteFile(p, []byte(f.file(t, "sample-n4.yaml")+"# hand edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := f.ed.DeleteItem("sample-n4.yaml", rev, sampleQ); !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
	if _, err := f.ed.DeleteSet("sample-n4.yaml", rev); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete set: err = %v, want ErrConflict", err)
	}
}

func TestAddQuestionAndGroup(t *testing.T) {
	f := newFixture(t, nil)
	q := `{"section":"grammar","prompt":"テスト","options":["a","b","c","d"],"answer":3,"tags":["new"]}`
	rs, id, err := f.ed.AddQuestion("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), "", []byte(q))
	if err != nil {
		t.Fatal(err)
	}
	if !content.ValidID(id) || len(id) != content.IDLength {
		t.Fatalf("id = %q", id)
	}
	if last := rs.Questions[len(rs.Questions)-1]; last.ID != id || !last.Editable {
		t.Fatalf("last question = %+v", last)
	}
	if !strings.Contains(f.file(t, "sample-n4.yaml"), "  - id: "+id+"\n    section: \"grammar\"\n") {
		t.Fatalf("new question not written as expected:\n%s", f.file(t, "sample-n4.yaml"))
	}

	gq := `{"prompt":"もう一つ","options":["a","b","c"],"answer":1}`
	_, qid, err := f.ed.AddQuestion("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), sampleGroup, []byte(gq))
	if err != nil {
		t.Fatal(err)
	}
	if q := findQuestion(f.store.Library(), qid); q == nil || q.Section != "reading" {
		t.Fatalf("group question = %+v", q)
	}

	g := `{"section":"reading","text":"本[ほん]を読[よ]みます。","questions":[` +
		`{"prompt":"何[なに]を読[よ]みますか。","options":["本","新聞","手紙"],"answer":1},` +
		`{"prompt":"だれが読[よ]みますか。","options":["わたし","母","兄"],"answer":1}]}`
	rs, gid, err := f.ed.AddGroup("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), []byte(g))
	if err != nil {
		t.Fatal(err)
	}
	last := rs.Groups[len(rs.Groups)-1]
	if last.ID != gid || len(last.Questions) != 2 || !content.ValidID(last.Questions[1].ID) {
		t.Fatalf("new group = %+v", last)
	}
	if lib := f.store.Library(); len(lib.Problems) != 0 {
		t.Fatalf("library problems: %v", lib.Problems)
	}
}

func TestAddRejects(t *testing.T) {
	f := newFixture(t, nil)
	rev := f.rev(t, "sample-n4.yaml")
	var bad *BadRequestError
	if _, _, err := f.ed.AddQuestion("sample-n4.yaml", rev, "", []byte(`{"id":"mine","prompt":"x"}`)); !errors.As(err, &bad) {
		t.Errorf("own id: err = %v", err)
	}
	if _, _, err := f.ed.AddQuestion("sample-n4.yaml", rev, sampleQ, []byte(`{"prompt":"x","options":["a","b","c"],"answer":1}`)); !errors.As(err, &bad) {
		t.Errorf("question as group: err = %v", err)
	}
	if _, _, err := f.ed.AddQuestion("sample-n4.yaml", rev, "noSuchGroup", []byte(`{"prompt":"x","options":["a","b","c"],"answer":1}`)); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing group: err = %v", err)
	}
	if _, _, err := f.ed.AddGroup("sample-n4.yaml", rev, []byte(`{"section":"reading","text":"x"}`)); !errors.As(err, &bad) {
		t.Errorf("group without questions: err = %v", err)
	}
	var ve *ValidationError
	if _, _, err := f.ed.AddQuestion("sample-n4.yaml", rev, "", []byte(`{"prompt":"x","options":["a","b","c"],"answer":1}`)); !errors.As(err, &ve) {
		t.Errorf("question without section: err = %v", err)
	}
}

func TestUpdateGroupKeepsQuestions(t *testing.T) {
	f := newFixture(t, nil)
	before := f.file(t, "sample-n4.yaml")
	rs, err := f.ed.Set("sample-n4.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal(rs.Groups[0].Data, &data); err != nil {
		t.Fatal(err)
	}
	data["tags"] = []string{"diary", "weekend"}
	body, _ := json.Marshal(data)
	if _, err := f.ed.UpdateItem("sample-n4.yaml", rs.Revision, sampleGroup, body); err != nil {
		t.Fatal(err)
	}
	after := f.file(t, "sample-n4.yaml")
	// json.Marshal of a Go map sorts keys; merge keeps the file's order anyway.
	want := strings.Replace(before, "    tags: [diary]\n", "    tags: [diary, \"weekend\"]\n", 1)
	if after != want {
		t.Fatalf("unexpected change:\n%s", diffLines(want, after))
	}
}

func TestDeleteItem(t *testing.T) {
	f := newFixture(t, nil)
	rs, err := f.ed.DeleteItem("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), sampleQ)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range rs.Questions {
		if q.ID == sampleQ {
			t.Fatal("question still listed")
		}
	}
	if findQuestion(f.store.Library(), sampleQ) != nil {
		t.Fatal("question still in library")
	}
	if _, err := f.ed.DeleteItem("sample-n4.yaml", rs.Revision, sampleQ); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: err = %v", err)
	}
	// A whole group.
	if _, err := f.ed.DeleteItem("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), sampleGroup); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(f.file(t, "sample-n4.yaml"), sampleGroup) {
		t.Fatal("group still in file")
	}
}

func TestDeleteLastGroupQuestionRefused(t *testing.T) {
	f := newFixture(t, map[string]string{"g.yaml": `schema: 1
title: G
level: N4
default_language: en
groups:
  - id: grp-1
    section: reading
    text: x
    questions:
      - id: only-q
        prompt: x
        options: [a, b, c]
        answer: 1
`})
	var bad *BadRequestError
	if _, err := f.ed.DeleteItem("g.yaml", f.rev(t, "g.yaml"), "only-q"); !errors.As(err, &bad) {
		t.Fatalf("err = %v, want BadRequestError", err)
	}
}

const brokenSet = `schema: 1
title: Broken
level: N4
section: grammar
default_language: en
questions:
  - id: good-1
    prompt: good
    options: [a, b, c]
    answer: 1
  - id: bad-1
    prompt: bad
    options: [a, b, c]
    answer: 9
`

func TestBrokenItemsDoNotBlockOtherEdits(t *testing.T) {
	f := newFixture(t, map[string]string{"broken.yaml": brokenSet})
	rs, err := f.ed.Set("broken.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Problems) != 1 || len(rs.Questions[1].Problems) != 1 || len(rs.Questions[0].Problems) != 0 {
		t.Fatalf("problem assignment: set %v, q1 %v, q2 %v", rs.Problems, rs.Questions[0].Problems, rs.Questions[1].Problems)
	}
	// Editing the good question works although bad-1 stays broken.
	rs, err = f.ed.UpdateItem("broken.yaml", rs.Revision, "good-1", []byte(`{"prompt":"better","options":["a","b","c"],"answer":2}`))
	if err != nil {
		t.Fatal(err)
	}
	// Saving the broken one unchanged is refused: an edited item must be valid.
	var ve *ValidationError
	if _, err := f.ed.UpdateItem("broken.yaml", rs.Revision, "bad-1", []byte(`{"prompt":"bad","options":["a","b","c"],"answer":9}`)); !errors.As(err, &ve) {
		t.Fatalf("err = %v, want ValidationError", err)
	}
	// Fixing it works.
	rs, err = f.ed.UpdateItem("broken.yaml", rs.Revision, "bad-1", []byte(`{"prompt":"bad","options":["a","b","c"],"answer":3}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Problems) != 0 {
		t.Fatalf("problems left: %v", rs.Problems)
	}
}

func TestSyntaxErrorIsReadOnly(t *testing.T) {
	f := newFixture(t, map[string]string{"syntax.yaml": "schema: [\n"})
	rs, err := f.ed.Set("syntax.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if rs.Editable || rs.ReadOnlyReason == "" || len(rs.Problems) == 0 {
		t.Fatalf("set = %+v", rs)
	}
	var ro *ReadOnlyError
	if _, err := f.ed.UpdateHeader("syntax.yaml", rs.Revision, []byte(`{"title":"x"}`)); !errors.As(err, &ro) {
		t.Fatalf("err = %v, want ReadOnlyError", err)
	}
}

func TestDuplicateIDInFileIsReadOnly(t *testing.T) {
	dup := strings.Replace(brokenSet, "id: bad-1", "id: good-1", 1)
	f := newFixture(t, map[string]string{"dup.yaml": dup})
	rs, err := f.ed.Set("dup.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if rs.Questions[0].Editable || rs.Questions[1].Editable {
		t.Fatal("duplicate ids marked editable")
	}
	var ro *ReadOnlyError
	if _, err := f.ed.DeleteItem("dup.yaml", rs.Revision, "good-1"); !errors.As(err, &ro) {
		t.Fatalf("err = %v, want ReadOnlyError", err)
	}
}

func TestCreateSetThenAddQuestion(t *testing.T) {
	f := newFixture(t, nil)
	rs, err := f.ed.CreateSet("week-3.yaml", []byte(`{"title":"Week 3","level":"N4","section":"grammar","default_language":"de"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !rs.Editable || len(rs.Problems) != 1 || rs.Problems[0].Message != msgNoQuestions {
		t.Fatalf("new set: %+v", rs)
	}
	want := "schema: 1\ntitle: \"Week 3\"\nlevel: \"N4\"\nsection: \"grammar\"\ndefault_language: \"de\"\n\nquestions: []\n"
	if got := f.file(t, "week-3.yaml"); got != want {
		t.Fatalf("file:\n%s\nwant:\n%s", got, want)
	}
	// The header can still be edited while the set has no questions.
	rs, err = f.ed.UpdateHeader("week-3.yaml", rs.Revision, []byte(`{"title":"Woche 3","level":"N4","section":"grammar","default_language":"de"}`))
	if err != nil {
		t.Fatal(err)
	}
	rs, _, err = f.ed.AddQuestion("week-3.yaml", rs.Revision, "", []byte(`{"prompt":"x","options":["a","b","c"],"answer":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Problems) != 0 {
		t.Fatalf("problems: %v", rs.Problems)
	}
	if f.store.Library().Set("week-3.yaml") == nil {
		t.Fatal("new set not loaded")
	}
	if !strings.Contains(f.file(t, "week-3.yaml"), "\nquestions:\n  - id: ") {
		t.Fatalf("flow list not converted:\n%s", f.file(t, "week-3.yaml"))
	}
}

func TestCreateSetRejects(t *testing.T) {
	f := newFixture(t, nil)
	header := []byte(`{"title":"T","level":"N4","default_language":"en"}`)
	if _, err := f.ed.CreateSet("sample-n4.yaml", header); !errors.Is(err, ErrExists) {
		t.Errorf("existing: err = %v", err)
	}
	var bad *BadRequestError
	for _, name := range []string{"../x.yaml", "x.json", "x/y.yaml"} {
		if _, err := f.ed.CreateSet(name, header); !errors.As(err, &bad) {
			t.Errorf("%q: err = %v", name, err)
		}
	}
	if _, err := f.ed.CreateSet("y.yaml", []byte(`{"title":"T","questions":[]}`)); !errors.As(err, &bad) {
		t.Errorf("questions in header: err = %v", err)
	}
	var ve *ValidationError
	if _, err := f.ed.CreateSet("z.yaml", []byte(`{"title":"T","level":"N9","default_language":"jp"}`)); !errors.As(err, &ve) || len(ve.Problems) != 2 {
		t.Errorf("invalid header: err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(f.sets(), "z.yaml")); err == nil {
		t.Error("invalid set was written")
	}
}

func TestUpdateHeader(t *testing.T) {
	f := newFixture(t, nil)
	before := f.file(t, "sample-n4.yaml")
	_, err := f.ed.UpdateHeader("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), []byte(`{"title":"Renamed","level":"N4","default_language":"en"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(before, "title: Sample set N4\n", "title: Renamed\n", 1)
	if got := f.file(t, "sample-n4.yaml"); got != want {
		t.Fatalf("unexpected change:\n%s", diffLines(want, got))
	}
	var ve *ValidationError
	if _, err := f.ed.UpdateHeader("sample-n4.yaml", f.rev(t, "sample-n4.yaml"), []byte(`{"level":"N4","default_language":"en"}`)); !errors.As(err, &ve) {
		t.Fatalf("missing title: err = %v", err)
	}
}

func TestDeleteSetMovesToBackups(t *testing.T) {
	f := newFixture(t, nil)
	backup, err := f.ed.DeleteSet("sample-n4.yaml", f.rev(t, "sample-n4.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if backup != "20261117-083000-deleted-sample-n4.yaml" {
		t.Fatalf("backup = %q", backup)
	}
	if _, err := os.Stat(filepath.Join(f.sets(), "sample-n4.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("set still in sets/")
	}
	data, err := os.ReadFile(filepath.Join(f.backups(), backup))
	if err != nil || string(data) != string(readSample(t)) {
		t.Fatalf("backup content differs: %v", err)
	}
	if f.store.Library().Set("sample-n4.yaml") != nil {
		t.Fatal("deleted set still loaded")
	}
}
