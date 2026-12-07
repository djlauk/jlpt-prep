package settings

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseValid(t *testing.T) {
	s, problems := Parse([]byte("language: de\ntheme: dark\nfurigana: false\nsprint_count: 25\n"))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	// stats_window, mini_exam, audio_plays are missing: older files keep
	// working with the defaults.
	want := Defaults()
	want.Language, want.Theme, want.Furigana, want.SprintCount = "de", "dark", false, 25
	if !reflect.DeepEqual(s, want) {
		t.Fatalf("got %+v, want %+v", s, want)
	}
}

func TestParseMissingFieldsUseDefaults(t *testing.T) {
	for _, data := range []string{"", "# only a comment\n", "theme: light\n"} {
		s, problems := Parse([]byte(data))
		if len(problems) != 0 {
			t.Fatalf("%q: problems: %v", data, problems)
		}
		want := Defaults()
		if strings.Contains(data, "theme") {
			want.Theme = "light"
		}
		if !reflect.DeepEqual(s, want) {
			t.Fatalf("%q: got %+v, want %+v", data, s, want)
		}
	}
}

func TestParseProblems(t *testing.T) {
	tests := []struct {
		name, data, wantMsg string
		wantLine            int
	}{
		{"syntax", "language: [\n", "YAML syntax error", 0},
		{"not a mapping", "- a\n- b\n", "must be a mapping", 1},
		{"unknown field", "language: en\nlanguge: de\n", `unknown field "languge"`, 2},
		{"duplicate", "theme: dark\ntheme: light\n", `duplicate field "theme"`, 2},
		{"bad language", "language: jp\n", "language must be one of", 1},
		{"bad theme", "theme: [dark]\n", "theme must be one of", 1},
		{"bad furigana", "furigana: yes\n", "furigana must be true or false", 1},
		{"sprint too big", "sprint_count: 51\n", "sprint_count must be", 1},
		{"sprint zero", "sprint_count: 0\n", "sprint_count must be", 1},
		{"sprint text", "sprint_count: \"10\"\n", "sprint_count must be", 1},
		{"window too small", "stats_window: 9\n", "stats_window must be", 1},
		{"window too big", "stats_window: 501\n", "stats_window must be", 1},
		{"plays zero", "audio_plays: 0\n", "audio_plays must be", 1},
		{"plays too big", "audio_plays: 10\n", "audio_plays must be", 1},
		{"exam not a mapping", "mini_exam: 8\n", "mini_exam must be a mapping", 1},
		{"exam unknown field", "mini_exam:\n  kanji: 3\n", `unknown field "kanji" in mini_exam`, 2},
		{"exam duplicate", "mini_exam:\n  grammar: 3\n  grammar: 4\n", `duplicate field "grammar" in mini_exam`, 3},
		{"exam negative", "mini_exam:\n  grammar: -1\n", "mini_exam.grammar must be", 2},
		{"exam questions too big", "mini_exam:\n  vocabulary: 51\n", "mini_exam.vocabulary must be", 2},
		{"exam units too big", "mini_exam:\n  listening: 11\n", "mini_exam.listening must be", 2},
		{"exam order short", "mini_exam:\n  order: [vocabulary, grammar, reading]\n", "mini_exam.order must", 2},
		{"exam order duplicate", "mini_exam:\n  order: [grammar, grammar, reading, listening]\n", "mini_exam.order must", 2},
		{"exam order unknown", "mini_exam:\n  order: [kanji, grammar, reading, listening]\n", "mini_exam.order must", 2},
		{"exam order not a list", "mini_exam:\n  order: grammar\n", "mini_exam.order must", 2},
		{"exam all zero", "mini_exam:\n  vocabulary: 0\n  grammar: 0\n  reading: 0\n  listening: 0\n", "at least one question", 1},
		{"conj not a mapping", "conjugation: 8\n", "conjugation must be a mapping", 1},
		{"conj unknown field", "conjugation:\n  verbs: 3\n", `unknown field "verbs" in conjugation`, 2},
		{"conj duplicate", "conjugation:\n  count: 3\n  count: 4\n", `duplicate field "count" in conjugation`, 3},
		{"conj levels empty", "conjugation:\n  levels: []\n", "conjugation.levels must", 2},
		{"conj level unknown", "conjugation:\n  levels: [N6]\n", "conjugation.levels must", 2},
		{"conj forms dup", "conjugation:\n  forms: [te, te]\n", "conjugation.forms must", 2},
		{"conj forms not a list", "conjugation:\n  forms: te\n", "conjugation.forms must", 2},
		{"conj count big", "conjugation:\n  count: 51\n", "conjugation.count must", 2},
		{"conj feedback", "conjugation:\n  feedback: later\n", "conjugation.feedback must", 2},
		{"conj adj form unknown", "conjugation:\n  adjective_forms: [te]\n", "conjugation.adjective_forms must", 2},
		{"conj adj levels dup", "conjugation:\n  adjective_levels: [N5, N5]\n", "conjugation.adjective_levels must", 2},
		{"conj no forms", "conjugation:\n  forms: []\n", "needs verb forms or adjective forms", 2},
		{"conj adj without levels", "conjugation:\n  adjective_levels: []\n  adjective_forms: [adj_te]\n", "conjugation.adjective_levels must", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, problems := Parse([]byte(tt.data))
			if len(problems) != 1 {
				t.Fatalf("problems = %v, want one", problems)
			}
			p := problems[0]
			if p.File != FileName || p.Line != tt.wantLine || !strings.Contains(p.Message, tt.wantMsg) {
				t.Fatalf("problem = %+v, want line %d with %q", p, tt.wantLine, tt.wantMsg)
			}
		})
	}
}

func TestParseKeepsValidFieldsOfBrokenFile(t *testing.T) {
	s, problems := Parse([]byte("language: de\ntheme: neon\nsprint_count: 20\n"))
	if len(problems) != 1 {
		t.Fatalf("problems = %v", problems)
	}
	if s.Language != "de" || s.SprintCount != 20 || s.Theme != Defaults().Theme {
		t.Fatalf("got %+v", s)
	}
}

func TestParseMiniExam(t *testing.T) {
	s, problems := Parse([]byte("mini_exam:\n  order: [listening, reading, grammar, vocabulary]\n  vocabulary: 0\n  reading: 2\naudio_plays: 4\n"))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	// Missing counts keep their standard value.
	want := MiniExam{Order: [4]string{"listening", "reading", "grammar", "vocabulary"}, Vocabulary: 0, Grammar: 8, Reading: 2, Listening: 3}
	if s.MiniExam != want || s.AudioPlays != 4 {
		t.Fatalf("got %+v plays %d, want %+v plays 4", s.MiniExam, s.AudioPlays, want)
	}
}

func TestParseMiniExamKeepsValidSubfields(t *testing.T) {
	s, problems := Parse([]byte("mini_exam:\n  order: [listening, reading, grammar, vocabulary]\n  grammar: many\n  reading: 2\n"))
	if len(problems) != 1 {
		t.Fatalf("problems = %v", problems)
	}
	if s.MiniExam.Order[0] != "listening" || s.MiniExam.Reading != 2 || s.MiniExam.Grammar != StandardMiniExam().Grammar {
		t.Fatalf("got %+v", s.MiniExam)
	}
}

func TestParseConjugationKeepsValidSubfields(t *testing.T) {
	s, problems := Parse([]byte("conjugation:\n  levels: [N4, N3]\n  forms: [nope]\n  count: 30\n"))
	if len(problems) != 1 {
		t.Fatalf("problems = %v", problems)
	}
	want := StandardConjugation()
	want.Levels, want.Count = []string{"N4", "N3"}, 30
	if !reflect.DeepEqual(s.Conjugation, want) {
		t.Fatalf("got %+v, want %+v", s.Conjugation, want)
	}
}

func TestParseMiniExamAllZeroKeepsOrder(t *testing.T) {
	s, _ := Parse([]byte("mini_exam:\n  order: [listening, reading, grammar, vocabulary]\n  vocabulary: 0\n  grammar: 0\n  reading: 0\n  listening: 0\n"))
	want := StandardMiniExam()
	want.Order = [4]string{"listening", "reading", "grammar", "vocabulary"}
	if s.MiniExam != want {
		t.Fatalf("got %+v, want %+v", s.MiniExam, want)
	}
}

func TestEncodeParseRoundTrip(t *testing.T) {
	want := Settings{
		Language: "de", Theme: "light", Furigana: false, SprintCount: 7, StatsWindow: 120,
		MiniExam: MiniExam{
			Order:      [4]string{"reading", "listening", "vocabulary", "grammar"},
			Vocabulary: 0, Grammar: 50, Reading: 10, Listening: 0,
		},
		AudioPlays: 9,
		Conjugation: Conjugation{
			Levels: []string{"N3", "N5"}, Forms: []string{"causative_passive", "te"},
			AdjectiveLevels: []string{"N4"}, AdjectiveForms: []string{"adj_sou", "adj_te"}, Count: 50, Feedback: "end",
		},
	}
	got, problems := Parse(Encode(want))
	if len(problems) != 0 || !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip = %+v %v, want %+v", got, problems, want)
	}
	// Adjectives only: verb forms and levels may be empty.
	want.Conjugation.Levels, want.Conjugation.Forms = []string{}, []string{}
	got, problems = Parse(Encode(want))
	if len(problems) != 0 || !reflect.DeepEqual(got, want) {
		t.Fatalf("adjectives only = %+v %v, want %+v", got, problems, want)
	}
}

// Settings files from before adjectives keep their verb setup; adjectives are off.
func TestParseConjugationWithoutAdjectives(t *testing.T) {
	s, problems := Parse([]byte("conjugation:\n  levels: [N4]\n  forms: [te]\n  count: 5\n  feedback: end\n"))
	if len(problems) != 0 {
		t.Fatalf("problems = %v", problems)
	}
	want := Conjugation{Levels: []string{"N4"}, Forms: []string{"te"}, AdjectiveLevels: []string{"N5"}, AdjectiveForms: []string{}, Count: 5, Feedback: "end"}
	if !reflect.DeepEqual(s.Conjugation, want) {
		t.Fatalf("got %+v, want %+v", s.Conjugation, want)
	}
}

func TestValidate(t *testing.T) {
	if err := Defaults().Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
	// Each case breaks one field of the defaults.
	for name, change := range map[string]func(*Settings){
		"language":           func(s *Settings) { s.Language = "fr" },
		"theme":              func(s *Settings) { s.Theme = "blue" },
		"sprint zero":        func(s *Settings) { s.SprintCount = 0 },
		"sprint too big":     func(s *Settings) { s.SprintCount = 51 },
		"window too small":   func(s *Settings) { s.StatsWindow = 9 },
		"window too big":     func(s *Settings) { s.StatsWindow = 501 },
		"plays zero":         func(s *Settings) { s.AudioPlays = 0 },
		"plays too big":      func(s *Settings) { s.AudioPlays = 10 },
		"exam negative":      func(s *Settings) { s.MiniExam.Grammar = -1 },
		"exam units big":     func(s *Settings) { s.MiniExam.Reading = 11 },
		"exam questions big": func(s *Settings) { s.MiniExam.Vocabulary = 51 },
		"exam order dup":     func(s *Settings) { s.MiniExam.Order[0] = s.MiniExam.Order[1] },
		"exam order empty":   func(s *Settings) { s.MiniExam.Order = [4]string{} },
		"exam all zero": func(s *Settings) {
			s.MiniExam.Vocabulary, s.MiniExam.Grammar, s.MiniExam.Reading, s.MiniExam.Listening = 0, 0, 0, 0
		},
		"conj no levels":    func(s *Settings) { s.Conjugation.Levels = nil },
		"conj bad level":    func(s *Settings) { s.Conjugation.Levels = []string{"N6"} },
		"conj dup level":    func(s *Settings) { s.Conjugation.Levels = []string{"N5", "N5"} },
		"conj no forms":     func(s *Settings) { s.Conjugation.Forms = []string{} },
		"conj bad form":     func(s *Settings) { s.Conjugation.Forms = []string{"future"} },
		"conj count zero":   func(s *Settings) { s.Conjugation.Count = 0 },
		"conj count big":    func(s *Settings) { s.Conjugation.Count = 51 },
		"conj bad feedback": func(s *Settings) { s.Conjugation.Feedback = "never" },
		"conj adj bad form": func(s *Settings) { s.Conjugation.AdjectiveForms = []string{"te"} },
		"conj adj no level": func(s *Settings) {
			s.Conjugation.AdjectiveLevels, s.Conjugation.AdjectiveForms = []string{}, []string{"adj_te"}
		},
	} {
		s := Defaults()
		change(&s)
		if err := s.Validate(); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestStoreMissingFile(t *testing.T) {
	st := NewStore(filepath.Join(t.TempDir(), FileName))
	state := st.Load()
	if state.Exists || len(state.Problems) != 0 || !reflect.DeepEqual(state.Settings, Defaults()) {
		t.Fatalf("state = %+v", state)
	}
}

func TestStoreSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	st := NewStore(path)
	want := Defaults()
	want.Language, want.Theme, want.Furigana, want.SprintCount, want.StatsWindow = "de", "dark", false, 15, 80
	want.MiniExam.Listening = 0
	want.AudioPlays = 1
	state, err := st.Save(want, false)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Exists || !reflect.DeepEqual(state.Settings, want) {
		t.Fatalf("after save: %+v", state)
	}
	// A new store (for example after a restart or from another browser) reads the file.
	if got := NewStore(path).Load(); !reflect.DeepEqual(got.Settings, want) || len(got.Problems) != 0 {
		t.Fatalf("reloaded: %+v", got)
	}
}

func TestStoreSaveRejectsInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if _, err := NewStore(path).Save(Settings{Language: "xx"}, false); err == nil {
		t.Fatal("want validation error")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid settings were written")
	}
}

func TestStoreBrokenFileNotOverwrittenWithoutConfirmation(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	broken := "language: de\ntheme: neon # hand-edited\n"
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	st := NewStore(path)

	state := st.Load()
	if !state.Exists || len(state.Problems) != 1 || state.Settings.Language != "de" {
		t.Fatalf("load: %+v", state)
	}

	if _, err := st.Save(Defaults(), false); !errors.Is(err, ErrBroken) {
		t.Fatalf("save without overwrite: err = %v, want ErrBroken", err)
	}
	if got, _ := os.ReadFile(path); string(got) != broken {
		t.Fatalf("file changed: %q", got)
	}

	state, err := st.Save(Defaults(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Problems) != 0 || !reflect.DeepEqual(state.Settings, Defaults()) {
		t.Fatalf("after overwrite: %+v", state)
	}
}

func TestStoreTooLarge(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(strings.Repeat("#", MaxFileSize+1)), 0o644); err != nil {
		t.Fatal(err)
	}
	state := NewStore(path).Load()
	if len(state.Problems) != 1 || !reflect.DeepEqual(state.Settings, Defaults()) {
		t.Fatalf("state = %+v", state)
	}
}
