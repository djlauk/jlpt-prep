package editor

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// newEmptyFixture is a data directory without sets or media.
func newEmptyFixture(t *testing.T) fixture {
	t.Helper()
	f := newFixture(t, nil)
	for _, d := range []string{f.sets(), f.media()} {
		if err := os.RemoveAll(d); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f.store.Reload()
	return f
}

type entry struct {
	name string
	data string
}

func zipOf(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func unzip(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = b
	}
	return out
}

func (f fixture) export(t *testing.T, sets ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := f.ed.Export(&buf, sets); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (f fixture) preview(t *testing.T, name string, data []byte) *ImportPreview {
	t.Helper()
	p, err := f.ed.PreviewImport(name, data)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (f fixture) mediaFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.media(), name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func questionCount(lib *content.Library) int {
	n := 0
	for _, s := range lib.Sets {
		n += s.QuestionCount()
	}
	return n
}

const newQuestion = `  - id: 0newQuestion0001
    section: grammar
    prompt: "テスト"
    options: ["a", "b", "c"]
    answer: 1
`

func TestExportContents(t *testing.T) {
	f := newFixture(t, nil)
	files := unzip(t, f.export(t, "sample-n4.yaml"))
	var names []string
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	want := []string{"media/sample-listening-01.mp3", "media/sample-map.svg", "sets/sample-n4.yaml"}
	if !slices.Equal(names, want) {
		t.Fatalf("entries = %v, want %v", names, want)
	}
	if string(files["sets/sample-n4.yaml"]) != string(readSample(t)) {
		t.Fatal("set file not exported byte for byte")
	}
	if !bytes.Equal(files["media/sample-map.svg"], f.mediaFile(t, "sample-map.svg")) {
		t.Fatal("media file differs")
	}
}

func TestExportRejects(t *testing.T) {
	f := newFixture(t, map[string]string{"broken.yaml": "title: [unclosed\n"})
	var buf bytes.Buffer
	var bad *BadRequestError
	if err := f.ed.Export(&buf, nil); !errors.As(err, &bad) {
		t.Fatalf("no sets: %v", err)
	}
	if err := f.ed.Export(&buf, []string{"missing.yaml"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if err := f.ed.Export(&buf, []string{"../sample-n4.yaml"}); !errors.As(err, &bad) {
		t.Fatalf("path: %v", err)
	}
	var ro *ReadOnlyError
	if err := f.ed.Export(&buf, []string{"broken.yaml"}); !errors.As(err, &ro) {
		t.Fatalf("broken: %v", err)
	}
}

// Acceptance criterion: export, then import into an empty data directory,
// gives identical questions and media.
func TestExportImportRoundTrip(t *testing.T) {
	src := newFixture(t, nil)
	data := src.export(t, "sample-n4.yaml")

	dst := newEmptyFixture(t)
	p := dst.preview(t, "export.zip", data)
	total := questionCount(src.store.Library())
	if p.Counts.New != total || p.Counts.Skipped != 0 || p.Counts.Updated != 0 || len(p.Problems) != 0 || len(p.Blocked) != 0 {
		t.Fatalf("preview: counts %+v, problems %v, blocked %v", p.Counts, p.Problems, p.Blocked)
	}
	for _, m := range p.Media {
		if m.Status != StatusNew {
			t.Fatalf("media %s: %s", m.Name, m.Status)
		}
	}
	if _, err := os.Stat(filepath.Join(dst.sets(), "sample-n4.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preview wrote a file")
	}
	res, err := dst.ed.ApplyImport(p.Token, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Files, []string{"sample-n4.yaml"}) || len(res.Media) != 2 {
		t.Fatalf("result = %+v", res)
	}
	if dst.file(t, "sample-n4.yaml") != string(readSample(t)) {
		t.Fatal("imported set file differs")
	}
	for _, n := range []string{"sample-map.svg", "sample-listening-01.mp3"} {
		if !bytes.Equal(dst.mediaFile(t, n), src.mediaFile(t, n)) {
			t.Fatalf("%s differs", n)
		}
	}
	lib := dst.store.Library()
	if questionCount(lib) != total || len(lib.Problems) != 0 {
		t.Fatalf("library after import: %d questions, problems %v", questionCount(lib), lib.Problems)
	}
	// The token is used up.
	if _, err := dst.ed.ApplyImport(p.Token, false, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second apply: %v", err)
	}
}

func TestImportUnchangedAndUpdated(t *testing.T) {
	f := newFixture(t, nil)
	data := f.export(t, "sample-n4.yaml")
	p := f.preview(t, "export.zip", data)
	if p.Counts.New != 0 || p.Counts.Updated != 0 || p.Counts.Unchanged == 0 {
		t.Fatalf("re-import counts = %+v", p.Counts)
	}
	res, err := f.ed.ApplyImport(p.Token, false, nil)
	if err != nil || len(res.Files) != 0 || len(res.Media) != 0 {
		t.Fatalf("apply unchanged: %+v, %v", res, err)
	}

	// Comments in the incoming file and in the local file: the local
	// file keeps its own around the replaced item.
	changed := strings.Replace(string(readSample(t)), `"毎朝[まいあさ]、新聞[しんぶん]を＿＿＿。"`, `"毎晩[まいばん]、新聞[しんぶん]を＿＿＿。"`, 1)
	p = f.preview(t, "sample-n4.yaml", []byte(changed))
	if p.Counts.Updated != 1 || p.Counts.New != 0 {
		t.Fatalf("counts = %+v", p.Counts)
	}
	for _, it := range p.Items {
		if it.ID == sampleQ && (it.Status != StatusUpdated || it.Target != "sample-n4.yaml") {
			t.Fatalf("item = %+v", it)
		}
	}
	if _, err := f.ed.ApplyImport(p.Token, false, nil); err != nil {
		t.Fatal(err)
	}
	if f.file(t, "sample-n4.yaml") != changed {
		t.Fatal("updated file is not the incoming file")
	}
	if q := findQuestion(f.store.Library(), sampleQ); q == nil || !strings.HasPrefix(q.Prompt, "毎晩") {
		t.Fatalf("question after import: %+v", q)
	}
}

func TestImportUpdatedItemStaysWhereItLives(t *testing.T) {
	f := newFixture(t, nil)
	// The question comes in another file; it is replaced in sample-n4.yaml.
	in := "schema: 1\ntitle: Other\nlevel: N4\ndefault_language: en\nquestions:\n" +
		"  - id: " + sampleQ + "\n    section: vocabulary\n    prompt: \"変更\"\n    options: [\"a\", \"b\", \"c\"]\n    answer: 2\n"
	p := f.preview(t, "other.yaml", []byte(in))
	if p.Counts.Updated != 1 || p.Items[0].Target != "sample-n4.yaml" {
		t.Fatalf("preview: %+v %+v", p.Counts, p.Items)
	}
	if _, err := f.ed.ApplyImport(p.Token, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(f.sets(), "other.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("other.yaml created without new questions")
	}
	if q := findQuestion(f.store.Library(), sampleQ); q == nil || q.Prompt != "変更" || q.Answer != 2 {
		t.Fatalf("question = %+v", q)
	}
	if !strings.Contains(f.file(t, "sample-n4.yaml"), "# Kanji reading: no furigana") {
		t.Fatal("comments of the local file lost")
	}
}

func TestImportNewItemsGoToSameNamedFile(t *testing.T) {
	f := newFixture(t, nil)
	// Different header and defaults: header ignored, defaults kept per item.
	in := "schema: 1\ntitle: Incoming title\nlevel: N5\nsection: grammar\ndefault_language: en\nquestions:\n" +
		"  - id: 0newQuestion0001\n    prompt: \"テスト\"\n    options: [\"a\", \"b\", \"c\"]\n    answer: 1\n"
	p := f.preview(t, "sample-n4.yaml", []byte(in))
	if p.Counts.New != 1 || p.Items[0].Target != "sample-n4.yaml" {
		t.Fatalf("preview: %+v %+v", p.Counts, p.Items)
	}
	if _, err := f.ed.ApplyImport(p.Token, false, nil); err != nil {
		t.Fatal(err)
	}
	text := f.file(t, "sample-n4.yaml")
	if !strings.Contains(text, "title: Sample set N4") || strings.Contains(text, "Incoming title") {
		t.Fatal("header of the local file changed")
	}
	q := findQuestion(f.store.Library(), "0newQuestion0001")
	if q == nil || q.Section != "grammar" || q.Level != "N5" {
		t.Fatalf("new question = %+v", q)
	}
}

func TestImportNewFileTakesHeader(t *testing.T) {
	f := newFixture(t, nil)
	in := "# my comment\nschema: 1\ntitle: Week 1\nlevel: N4\ndefault_language: de\nquestions:\n" + newQuestion
	p := f.preview(t, "week-1.yaml", []byte(in))
	if p.Counts.New != 1 || p.Items[0].Target != "week-1.yaml" {
		t.Fatalf("preview: %+v %+v", p.Counts, p.Items)
	}
	if _, err := f.ed.ApplyImport(p.Token, false, nil); err != nil {
		t.Fatal(err)
	}
	if f.file(t, "week-1.yaml") != in {
		t.Fatal("new file is not the incoming file")
	}
}

func TestImportNewFileWithoutTakenItems(t *testing.T) {
	f := newFixture(t, nil)
	// One new question, one update of a sample question: the new file only
	// holds the new one.
	in := "schema: 1\ntitle: Mixed\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion +
		"  - id: " + sampleQ + "\n    section: vocabulary\n    prompt: \"変更\"\n    options: [\"a\", \"b\", \"c\"]\n    answer: 2\n"
	p := f.preview(t, "mixed.yaml", []byte(in))
	if p.Counts.New != 1 || p.Counts.Updated != 1 {
		t.Fatalf("counts = %+v", p.Counts)
	}
	if _, err := f.ed.ApplyImport(p.Token, false, nil); err != nil {
		t.Fatal(err)
	}
	text := f.file(t, "mixed.yaml")
	if !strings.Contains(text, "0newQuestion0001") || strings.Contains(text, sampleQ) {
		t.Fatalf("mixed.yaml:\n%s", text)
	}
	if lib := f.store.Library(); len(lib.Problems) != 0 {
		t.Fatalf("problems: %v", lib.Problems)
	}
}

func TestImportProblemsNeedValidOnly(t *testing.T) {
	f := newFixture(t, nil)
	in := "schema: 1\ntitle: Week\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion +
		"  - id: 0badQuestion0001\n    section: grammar\n    prompt: \"x\"\n    options: [\"a\", \"b\", \"c\"]\n"
	p := f.preview(t, "week.yaml", []byte(in))
	if p.Counts.New != 1 || p.Counts.Skipped != 1 || len(p.Problems) == 0 {
		t.Fatalf("preview: %+v %v", p.Counts, p.Problems)
	}
	if pr := p.Problems[0]; pr.File != "week.yaml" || pr.Line == 0 {
		t.Fatalf("problem without location: %+v", pr)
	}
	var bad *BadRequestError
	if _, err := f.ed.ApplyImport(p.Token, false, nil); !errors.As(err, &bad) {
		t.Fatalf("apply without validOnly: %v", err)
	}
	if _, err := os.Stat(filepath.Join(f.sets(), "week.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("written without consent")
	}
	if _, err := f.ed.ApplyImport(p.Token, true, nil); err != nil {
		t.Fatal(err)
	}
	text := f.file(t, "week.yaml")
	if !strings.Contains(text, "0newQuestion0001") || strings.Contains(text, "0badQuestion0001") {
		t.Fatalf("week.yaml:\n%s", text)
	}
}

const otherSVG = `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`

func mediaImport(t *testing.T) []byte {
	t.Helper()
	set := "schema: 1\ntitle: Pics\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion +
		"    image:\n      file: sample-map.svg\n"
	return zipOf(t, entry{"sets/pics.yaml", set}, entry{"media/sample-map.svg", otherSVG})
}

func TestImportMediaConflict(t *testing.T) {
	for _, tc := range []struct {
		choice   MediaChoice
		wantRef  string
		wantFile string // content of sample-map.svg afterwards: "old" or "new"
	}{
		{ChoiceKeepBoth, "sample-map-2.svg", "old"},
		{ChoiceReplace, "sample-map.svg", "new"},
		{ChoiceSkip, "sample-map.svg", "old"},
	} {
		t.Run(string(tc.choice), func(t *testing.T) {
			f := newFixture(t, nil)
			old := f.mediaFile(t, "sample-map.svg")
			p := f.preview(t, "pics.zip", mediaImport(t))
			if len(p.Media) != 1 || p.Media[0].Status != MediaConflict || p.Media[0].Suggestion != "sample-map-2.svg" {
				t.Fatalf("media = %+v", p.Media)
			}
			var bad *BadRequestError
			if _, err := f.ed.ApplyImport(p.Token, false, nil); !errors.As(err, &bad) {
				t.Fatalf("apply without choice: %v", err)
			}
			if _, err := f.ed.ApplyImport(p.Token, false, map[string]MediaChoice{"sample-map.svg": tc.choice}); err != nil {
				t.Fatal(err)
			}
			q := findQuestion(f.store.Library(), "0newQuestion0001")
			if q == nil || q.Image == nil || q.Image.File != tc.wantRef {
				t.Fatalf("question = %+v", q)
			}
			got := f.mediaFile(t, "sample-map.svg")
			if (tc.wantFile == "old") != bytes.Equal(got, old) {
				t.Fatalf("sample-map.svg: want %s content", tc.wantFile)
			}
			if tc.choice == ChoiceKeepBoth && string(f.mediaFile(t, "sample-map-2.svg")) != otherSVG {
				t.Fatal("incoming file not saved under the new name")
			}
		})
	}
}

func TestImportMissingAndUnusedMedia(t *testing.T) {
	f := newFixture(t, nil)
	set := "schema: 1\ntitle: Pics\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion +
		"    image:\n      file: nowhere.png\n"
	p := f.preview(t, "pics.zip", zipOf(t, entry{"sets/pics.yaml", set}, entry{"media/extra.svg", otherSVG}))
	if !slices.Equal(p.MissingMedia, []string{"nowhere.png"}) || p.Counts.Skipped != 1 {
		t.Fatalf("missing = %v, counts %+v", p.MissingMedia, p.Counts)
	}
	if len(p.Media) != 1 || p.Media[0].Status != MediaUnused {
		t.Fatalf("media = %+v", p.Media)
	}
}

func TestImportRejectsUnsafeZIPPaths(t *testing.T) {
	set := "schema: 1\ntitle: X\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion
	for _, name := range []string{
		"../evil.yaml", "sets/../../evil.yaml", "/etc/evil.yaml", `sets\..\evil.yaml`,
		"C:/evil.yaml", "c:evil.yaml", "sets/./a.yaml", "sets//a.yaml", "media/\x01.png",
	} {
		t.Run(name, func(t *testing.T) {
			f := newEmptyFixture(t)
			data := zipOf(t, entry{"sets/ok.yaml", set}, entry{name, set})
			_, err := f.ed.PreviewImport("x.zip", data)
			var bad *BadRequestError
			if !errors.As(err, &bad) || !strings.Contains(err.Error(), "unsafe entry") {
				t.Fatalf("err = %v", err)
			}
			if entries, _ := os.ReadDir(f.sets()); len(entries) != 0 {
				t.Fatal("something was written")
			}
		})
	}
}

func TestImportLeavesOutOtherEntries(t *testing.T) {
	f := newEmptyFixture(t)
	set := "schema: 1\ntitle: X\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion
	data := zipOf(t,
		entry{"sets/ok.yaml", set},
		entry{"sets/sub/deep.yaml", set},
		entry{"readme.txt", "hi"},
		entry{"sets/notes.txt", "hi"},
		entry{"media/bad name.png", "x"},
		entry{"media/fake.png", "not a png"},
		entry{"sets/OK.yaml", set},
		entry{"sets/big.yaml", strings.Repeat("#", content.MaxSetFileSize+1)},
	)
	p := f.preview(t, "x.zip", data)
	left := map[string]bool{}
	for _, pr := range p.Problems {
		if strings.HasPrefix(pr.Message, "left out:") {
			left[pr.File] = true
		}
	}
	for _, n := range []string{"sets/sub/deep.yaml", "readme.txt", "sets/notes.txt", "media/bad name.png", "media/fake.png", "sets/OK.yaml", "sets/big.yaml"} {
		if !left[n] {
			t.Errorf("%s not left out (problems %v)", n, p.Problems)
		}
	}
	if p.Counts.New != 1 {
		t.Fatalf("counts = %+v", p.Counts)
	}
}

func TestImportSkipsIDConflicts(t *testing.T) {
	f := newFixture(t, nil)
	groupQ := "5dN44OQHz96djXzZzIFEUI" // a question inside sampleGroup
	in := "schema: 1\ntitle: X\nlevel: N4\ndefault_language: en\nquestions:\n" +
		// A group question can't become a single question.
		"  - id: " + groupQ + "\n    section: grammar\n    prompt: \"x\"\n    options: [\"a\", \"b\", \"c\"]\n    answer: 1\n" +
		// A group can't become a question.
		"  - id: " + sampleGroup + "\n    section: grammar\n    prompt: \"x\"\n    options: [\"a\", \"b\", \"c\"]\n    answer: 1\n" +
		// Used twice in the import: the second is skipped.
		newQuestion + newQuestion
	p := f.preview(t, "x.yaml", []byte(in))
	if p.Counts.New != 1 || p.Counts.Skipped != 3 {
		t.Fatalf("counts = %+v, problems %v", p.Counts, p.Problems)
	}
}

func TestImportStaleAndExpired(t *testing.T) {
	f := newFixture(t, nil)
	in := "schema: 1\ntitle: X\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion
	p := f.preview(t, "x.yaml", []byte(in))
	if err := os.WriteFile(filepath.Join(f.sets(), "other.yaml"), []byte(in), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := f.ed.ApplyImport(p.Token, false, nil); !errors.Is(err, ErrStale) {
		t.Fatalf("stale: %v", err)
	}

	f = newFixture(t, nil)
	p = f.preview(t, "x.yaml", []byte(in))
	now := time.Date(2026, 11, 17, 9, 1, 0, 0, time.UTC) // 31 minutes later
	f.ed.opts.Now = func() time.Time { return now }
	if _, err := f.ed.ApplyImport(p.Token, false, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired: %v", err)
	}
}

func TestImportBlockedBySyntaxError(t *testing.T) {
	f := newFixture(t, map[string]string{"broken.yaml": "title: [unclosed\n"})
	in := "schema: 1\ntitle: X\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion
	var ro *ReadOnlyError
	if _, err := f.ed.PreviewImport("x.yaml", []byte(in)); !errors.As(err, &ro) {
		t.Fatalf("err = %v", err)
	}
}

func TestImportFileNames(t *testing.T) {
	f := newFixture(t, nil)
	var bad *BadRequestError
	for _, name := range []string{"evil.exe", "a:b.yaml", ""} {
		if _, err := f.ed.PreviewImport(name, []byte("schema: 1\n")); !errors.As(err, &bad) {
			t.Errorf("%q: %v", name, err)
		}
	}
	// Browsers may send a full path; only the base name counts.
	in := "schema: 1\ntitle: X\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion
	p := f.preview(t, `C:\Users\me\week.yaml`, []byte(in))
	if p.Items[0].Target != "week.yaml" {
		t.Fatalf("target = %q", p.Items[0].Target)
	}
	if _, err := f.ed.PreviewImport("x.zip", []byte("PK\x03\x04garbage")); !errors.As(err, &bad) {
		t.Fatalf("broken zip: %v", err)
	}
}

func TestDiscardImport(t *testing.T) {
	f := newFixture(t, nil)
	in := "schema: 1\ntitle: X\nlevel: N4\ndefault_language: en\nquestions:\n" + newQuestion
	p := f.preview(t, "x.yaml", []byte(in))
	f.ed.DiscardImport(p.Token)
	if _, err := f.ed.ApplyImport(p.Token, false, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after discard: %v", err)
	}
}

func TestImportUpdatesGroupAsUnit(t *testing.T) {
	f := newFixture(t, nil)
	sample := string(readSample(t))
	// Drop the group's last question: the update replaces the whole group.
	start := strings.Index(sample, "      - id: 5kigUIvq9zFcDlQySZrXGI")
	end := strings.Index(sample, "  - id: 3nYI5nmSMirpexOWakMaaX")
	if start < 0 || end < start {
		t.Fatal("sample layout changed")
	}
	changed := sample[:start] + sample[end:]
	p := f.preview(t, "sample-n4.yaml", []byte(changed))
	if p.Counts.Updated != 2 || p.Counts.New != 0 {
		t.Fatalf("counts = %+v", p.Counts)
	}
	if _, err := f.ed.ApplyImport(p.Token, false, nil); err != nil {
		t.Fatal(err)
	}
	if findQuestion(f.store.Library(), "5kigUIvq9zFcDlQySZrXGI") != nil {
		t.Fatal("dropped group question still there")
	}
}
