package content

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

const validAdjectives = `schema: 1
title: "Test adjectives"
level: N5
default_language: en
adjectives:
  - id: adj-takai
    adjective: 高[たか]い
    class: i
    meaning: { en: "high", de: "hoch" }
  - id: adj-kirei
    adjective: きれい
    class: na
    level: N4
    meaning: { en: "pretty" }
    tags: [looks]
  - id: adj-suki
    adjective: 好[す]き
    class: na
    meaning: { en: "liked" }
    skip: [adj_sa]
  - id: adj-handsome
    adjective: ハンサム
    class: na
    meaning: { en: "handsome" }
  - id: adj-cool
    adjective: クール
    class: na
    meaning: { en: "cool" }
`

func TestParseAdjectiveListValid(t *testing.T) {
	l, problems := ParseAdjectiveList("a.yaml", []byte(validAdjectives))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if l.ID != "a.yaml" || l.Title != "Test adjectives" || l.Level != "N5" || len(l.Adjectives) != 5 {
		t.Fatalf("header or count wrong: %+v", l)
	}
	want := Adjective{ID: "adj-kirei", Adjective: "きれい", Class: "na", Level: "N4",
		Meaning: LangMap{{"en", "pretty"}}, Tags: []string{"looks"}, Skip: []string{}, Line: 10}
	if !reflect.DeepEqual(l.Adjectives[1], want) {
		t.Fatalf("got  %+v\nwant %+v", l.Adjectives[1], want)
	}
	if got := l.Adjectives[2].Skip; !reflect.DeepEqual(got, []string{"adj_sa"}) {
		t.Errorf("skip = %v", got)
	}
}

func TestCheckAdjective(t *testing.T) {
	tests := []struct {
		adj, class, wantErr string
	}{
		{"高[たか]い", "i", ""},
		{"いい", "i", ""},
		{"静[しず]か", "na", ""},
		{"きれい", "na", ""},
		{"クール", "na", ""},
		{"静[しず]か", "i", "class i"},
		{"高[たかい]", "i", "class i"},
		{"高い", "i", "every kanji needs a reading"},
		{"たかいa", "i", "only kanji"},
	}
	for _, tt := range tests {
		t.Run(tt.adj+"/"+tt.class, func(t *testing.T) {
			err := CheckFurigana(tt.adj)
			if err == nil {
				err = checkAdjective(tt.adj, tt.class)
			}
			switch {
			case tt.wantErr == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tt.wantErr != "" && err == nil:
				t.Fatalf("want error containing %q", tt.wantErr)
			case tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr):
				t.Fatalf("error %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestParseAdjectiveListProblems(t *testing.T) {
	head := "schema: 1\ntitle: t\nlevel: N5\ndefault_language: en\n"
	tests := []struct {
		name, yaml, want string
		keep             int // adjectives kept; -1: whole file skipped
	}{
		{"bad class", head + "adjectives:\n  - { id: abc, adjective: きれい, class: no, meaning: { en: x } }\n", "unknown class", 0},
		{"verb skip", head + "adjectives:\n  - { id: abc, adjective: きれい, class: na, meaning: { en: x }, skip: [te] }\n", "unknown form", 0},
		{"verb field", head + "adjectives:\n  - { id: abc, verb: きれい, class: na, meaning: { en: x } }\n", "verb", 0},
		{"empty", head + "adjectives: []\n", "adjectives is empty", -1},
		{"verbs key", head + "verbs:\n  - { id: abc, verb: かく, class: godan, meaning: { en: x } }\n", "verbs", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, problems := ParseAdjectiveList("a.yaml", []byte(tt.yaml))
			if len(problems) == 0 || !strings.Contains(problems[0].Message, tt.want) {
				t.Fatalf("problems %v, want one containing %q", problems, tt.want)
			}
			if tt.keep < 0 {
				if l != nil {
					t.Fatalf("want file skipped, got %d adjectives", len(l.Adjectives))
				}
				return
			}
			if l == nil || len(l.Adjectives) != tt.keep {
				t.Fatalf("want %d adjectives kept, got %+v", tt.keep, l)
			}
		})
	}
}

// IDs are unique across verbs and adjectives; verbs load first.
func TestLoadWordsSharedIDs(t *testing.T) {
	dir := t.TempDir()
	verbs, adjs := filepath.Join(dir, "verbs"), filepath.Join(dir, "adjectives")
	for _, d := range []string{verbs, adjs} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(verbs, "v.yaml"), []byte(validVerbs), 0o644); err != nil {
		t.Fatal(err)
	}
	adj := strings.Replace(validAdjectives, "id: adj-takai", "id: verb-taberu", 1)
	if err := os.WriteFile(filepath.Join(adjs, "a.yaml"), []byte(adj), 0o644); err != nil {
		t.Fatal(err)
	}
	w := LoadWords(verbs, adjs)
	if len(w.Verbs.Lists[0].Verbs) != 5 || len(w.Adjectives.Lists[0].Adjectives) != 4 {
		t.Fatalf("counts: %d verbs, %d adjectives", len(w.Verbs.Lists[0].Verbs), len(w.Adjectives.Lists[0].Adjectives))
	}
	if len(w.Adjectives.Problems) != 1 || w.Adjectives.Problems[0].String() !=
		`adjectives/a.yaml:6: duplicate id "verb-taberu" (first used in verbs/v.yaml line 6); skipped` {
		t.Fatalf("problems: %v", w.Adjectives.Problems)
	}
}

// The form keys are listed in docs/adjective-format.md; web/src/lib/conjugation
// checks the same table.
func TestAdjectiveFormsMatchDocs(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "adjective-format.md"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range regexp.MustCompile("(?m)^\\| `([a-z_]+)` \\| N[1-5] \\|").FindAllStringSubmatch(string(doc), -1) {
		got = append(got, m[1])
	}
	if !reflect.DeepEqual(got, AdjectiveForms) {
		t.Fatalf("docs/adjective-format.md forms\n%v\nAdjectiveForms\n%v", got, AdjectiveForms)
	}
}

// TestSampleAdjectives loads only the shipped sample list; other lists in
// data/adjectives are the user's.
func TestSampleAdjectives(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "data", "adjectives", "sample-adjectives.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	l, problems := ParseAdjectiveList("sample-adjectives.yaml", data)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	have := map[string]bool{}
	for _, a := range l.Adjectives {
		have[a.Class] = true
		have[PlainText(a.Adjective)] = true
	}
	for _, want := range []string{ClassI, ClassNa, "いい", "かっこいい", "ない", "同じ", "きれい"} {
		if !have[want] {
			t.Errorf("sample lacks %s", want)
		}
	}
}
