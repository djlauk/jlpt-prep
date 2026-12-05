package content

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const validExam = `schema: 1
title: { en: "Test exam", de: "Testprüfung" }
level: N4
parts:
  - id: one
    title: { en: "One" }
    minutes: 10
    questions: { vocabulary: 3, grammar: 2 }
  - id: two
    title: { en: "Two" }
    minutes: 5
    questions: { listening: 4 }
scoring:
  pass_total: 50
  sections:
    - id: language
      title: { en: "Language" }
      sections: [vocabulary, grammar]
      max: 60
      pass: 20
    - id: listening
      title: { en: "Listening" }
      sections: [listening]
      max: 40
      pass: 10
`

func TestParseExamValid(t *testing.T) {
	e, problems := ParseExam("test.yaml", []byte(validExam))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	want := &Exam{
		ID: "test.yaml", Schema: 1, Level: "N4", AudioPlays: 1,
		Title: LangMap{{"en", "Test exam"}, {"de", "Testprüfung"}},
		Parts: []ExamPart{
			{ID: "one", Title: LangMap{{"en", "One"}}, Minutes: 10,
				Questions: []SectionCount{{"vocabulary", 3}, {"grammar", 2}}},
			{ID: "two", Title: LangMap{{"en", "Two"}}, Minutes: 5,
				Questions: []SectionCount{{"listening", 4}}},
		},
		Scoring: ExamScoring{PassTotal: 50, Sections: []ScoringSection{
			{ID: "language", Title: LangMap{{"en", "Language"}}, Sections: []string{"vocabulary", "grammar"}, Max: 60, Pass: 20},
			{ID: "listening", Title: LangMap{{"en", "Listening"}}, Sections: []string{"listening"}, Max: 40, Pass: 10},
		}},
	}
	if !reflect.DeepEqual(e, want) {
		t.Fatalf("got  %+v\nwant %+v", e, want)
	}
}

func TestParseExamAudioPlays(t *testing.T) {
	e, problems := ParseExam("t.yaml", []byte(strings.Replace(validExam, "level: N4\n", "level: N4\naudio_plays: 3\n", 1)))
	if len(problems) != 0 || e.AudioPlays != 3 {
		t.Fatalf("plays = %v, problems %v", e, problems)
	}
}

func TestParseExamProblems(t *testing.T) {
	tests := []struct {
		name, old, new, wantMsg string
		wantLine                int
	}{
		{"syntax", "level: N4\n", "level: [\n", "YAML syntax error", 4},
		{"unknown field", "level: N4\n", "level: N4\ncolour: red\n", `unknown field "colour" in exam`, 4},
		{"schema", "schema: 1", "schema: 2", "unsupported schema 2", 1},
		{"title not a map", `title: { en: "Test exam", de: "Testprüfung" }`, `title: "Test"`, "title must map language codes", 2},
		{"bad language", `de: "Testprüfung"`, `jp: "Test"`, `unknown language code "jp"`, 2},
		{"level", "level: N4", "level: N6", `unknown level "N6"`, 3},
		{"plays zero", "level: N4\n", "level: N4\naudio_plays: 0\n", "audio_plays must be 1 to 9", 4},
		{"plays too big", "level: N4\n", "level: N4\naudio_plays: 10\n", "audio_plays must be 1 to 9", 4},
		{"no parts", "parts:\n  - id: one", "parts: []\nx:\n  - id: one", "", 0}, // replaced below
		{"part id", "id: one", "id: One", `part id "One"`, 5},
		{"duplicate part id", "id: two", "id: one", `duplicate part id "one"`, 9},
		{"minutes zero", "minutes: 10", "minutes: 0", "minutes must be 1 to 300", 7},
		{"minutes text", "minutes: 10", "minutes: ten", "minutes must be a whole number", 7},
		{"unknown section", "vocabulary: 3, grammar: 2", "vocabulary: 3, kanji: 2", `unknown section "kanji"`, 8},
		{"count zero", "vocabulary: 3,", "vocabulary: 0,", "questions.vocabulary must be 1 to 200", 8},
		{"questions empty", "{ vocabulary: 3, grammar: 2 }", "{}", "questions is empty", 8},
		{"section in two parts", "{ listening: 4 }", "{ listening: 4, grammar: 1 }", `section "grammar" is already used in part "one"`, 12},
		{"unscored section", "sections: [vocabulary, grammar]", "sections: [vocabulary]", `section "grammar" (part "one") is in no scoring section`, 14},
		{"scored twice", "sections: [listening]", "sections: [listening, grammar]", `section "grammar" is already scored in "language"`, 23},
		{"scored but no part", "sections: [listening]", "sections: [listening, reading]", `section "reading" is in no part`, 23},
		{"pass above max", "pass: 20", "pass: 61", "pass must be 0 to max (60)", 20},
		{"pass_total above sum", "pass_total: 50", "pass_total: 101", "pass_total must be 0 to 100", 14},
		{"missing scoring", "scoring:\n", "scorin:\n", `unknown field "scorin" in exam`, 13},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "no parts" {
				data := validExam[:strings.Index(validExam, "parts:")] + "parts: []\n" + validExam[strings.Index(validExam, "scoring:"):]
				e, problems := ParseExam("t.yaml", []byte(data))
				if e != nil || !hasProblem(problems, wantProblem{msg: "parts is empty"}) {
					t.Fatalf("problems = %v", problems)
				}
				return
			}
			if !strings.Contains(validExam, tt.old) {
				t.Fatalf("validExam has no %q", tt.old)
			}
			e, problems := ParseExam("t.yaml", []byte(strings.Replace(validExam, tt.old, tt.new, 1)))
			if e != nil {
				t.Fatal("exam with problems must be skipped")
			}
			for _, p := range problems {
				if strings.Contains(p.Message, tt.wantMsg) && p.Line == tt.wantLine && p.File == "t.yaml" {
					return
				}
			}
			t.Fatalf("problems = %v, want line %d with %q", problems, tt.wantLine, tt.wantMsg)
		})
	}
}

func TestLoadExams(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.yaml", validExam)
	write("b.yml", "schema: 1\n")
	write("notes.txt", "ignored")
	exams := LoadExams(dir)
	if len(exams.Exams) != 1 || exams.Exams[0].ID != "a.yaml" {
		t.Fatalf("exams = %+v", exams.Exams)
	}
	if len(exams.Problems) == 0 {
		t.Fatal("want problems for b.yml")
	}
	for _, p := range exams.Problems {
		if p.File != "exams/b.yml" {
			t.Errorf("problem file = %q, want exams/b.yml", p.File)
		}
	}
}

func TestLoadExamsMissingDir(t *testing.T) {
	exams := LoadExams(filepath.Join(t.TempDir(), "nope"))
	if len(exams.Exams) != 0 || len(exams.Problems) != 1 || exams.Problems[0].File != "exams/" {
		t.Fatalf("exams = %+v", exams)
	}
}

func TestExamStoreReload(t *testing.T) {
	dir := t.TempDir()
	st := NewExamStore(dir)
	if len(st.Exams().Exams) != 0 {
		t.Fatal("want no exams")
	}
	if err := os.WriteFile(filepath.Join(dir, "x.yaml"), []byte(validExam), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := st.Reload(); len(got.Exams) != 1 || st.Exams() != got {
		t.Fatalf("after reload: %+v", got)
	}
}

// TestSampleExam loads a copy of the shipped data/exams/n4.yaml and expects
// the N4 structure researched in milestone 7. Other exam files there are the
// user's and stay out.
func TestSampleExam(t *testing.T) {
	dst := t.TempDir()
	copyFile(t, filepath.Join("..", "..", "data", "exams", "n4.yaml"), filepath.Join(dst, "n4.yaml"))
	exams := LoadExams(dst)
	for _, p := range exams.Problems {
		t.Errorf("problem: %s", p)
	}
	if len(exams.Exams) != 1 {
		t.Fatalf("exams = %d, want 1", len(exams.Exams))
	}
	e := exams.Exams[0]
	if e.ID != "n4.yaml" || e.Level != "N4" || e.AudioPlays != 1 || len(e.Parts) != 3 {
		t.Fatalf("exam = %+v", e)
	}
	minutes := []int{e.Parts[0].Minutes, e.Parts[1].Minutes, e.Parts[2].Minutes}
	if !reflect.DeepEqual(minutes, []int{25, 55, 35}) {
		t.Errorf("minutes = %v", minutes)
	}
	if e.Scoring.PassTotal != 90 || e.Scoring.Sections[0].Max != 120 || e.Scoring.Sections[0].Pass != 38 ||
		e.Scoring.Sections[1].Max != 60 || e.Scoring.Sections[1].Pass != 19 {
		t.Errorf("scoring = %+v", e.Scoring)
	}
}
