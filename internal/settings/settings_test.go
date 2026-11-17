package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseValid(t *testing.T) {
	s, problems := Parse([]byte("language: de\ntheme: dark\nfurigana: false\nsprint_count: 25\n"))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	// stats_window is missing: older files keep working with the default.
	want := Settings{Language: "de", Theme: "dark", Furigana: false, SprintCount: 25, StatsWindow: 50}
	if s != want {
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
		if s != want {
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

func TestEncodeParseRoundTrip(t *testing.T) {
	want := Settings{Language: "de", Theme: "light", Furigana: false, SprintCount: 7, StatsWindow: 120}
	got, problems := Parse(Encode(want))
	if len(problems) != 0 || got != want {
		t.Fatalf("round trip = %+v %v, want %+v", got, problems, want)
	}
}

func TestValidate(t *testing.T) {
	if err := Defaults().Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
	for _, s := range []Settings{
		{Language: "fr", Theme: "system", SprintCount: 10, StatsWindow: 50},
		{Language: "en", Theme: "blue", SprintCount: 10, StatsWindow: 50},
		{Language: "en", Theme: "system", SprintCount: 0, StatsWindow: 50},
		{Language: "en", Theme: "system", SprintCount: 51, StatsWindow: 50},
		{Language: "en", Theme: "system", SprintCount: 10, StatsWindow: 9},
		{Language: "en", Theme: "system", SprintCount: 10, StatsWindow: 501},
	} {
		if err := s.Validate(); err == nil {
			t.Errorf("%+v: want error", s)
		}
	}
}

func TestStoreMissingFile(t *testing.T) {
	st := NewStore(filepath.Join(t.TempDir(), FileName))
	state := st.Load()
	if state.Exists || len(state.Problems) != 0 || state.Settings != Defaults() {
		t.Fatalf("state = %+v", state)
	}
}

func TestStoreSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	st := NewStore(path)
	want := Settings{Language: "de", Theme: "dark", Furigana: false, SprintCount: 15, StatsWindow: 80}
	state, err := st.Save(want, false)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Exists || state.Settings != want {
		t.Fatalf("after save: %+v", state)
	}
	// A new store (for example after a restart or from another browser) reads the file.
	if got := NewStore(path).Load(); got.Settings != want || len(got.Problems) != 0 {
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
	if len(state.Problems) != 0 || state.Settings != Defaults() {
		t.Fatalf("after overwrite: %+v", state)
	}
}

func TestStoreTooLarge(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(strings.Repeat("#", MaxFileSize+1)), 0o644); err != nil {
		t.Fatal(err)
	}
	state := NewStore(path).Load()
	if len(state.Problems) != 1 || state.Settings != Defaults() {
		t.Fatalf("state = %+v", state)
	}
}
