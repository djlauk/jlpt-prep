package content

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

const validVerbs = `schema: 1
title: "Test verbs"
level: N5
default_language: en
verbs:
  - id: verb-taberu
    verb: 食[た]べる
    class: ichidan
    meaning: { en: "to eat", de: "essen" }
  - id: verb-kaeru
    verb: 帰[かえ]る
    class: godan
    level: N4
    meaning: { en: "to go home" }
    tags: [movement]
  - id: verb-benkyou
    verb: 勉強[べんきょう]する
    class: suru
    meaning: { en: "to study" }
  - id: verb-motte-kuru
    verb: 持[も]って来[く]る
    class: kuru
    meaning: { en: "to bring" }
  - id: verb-wakaru
    verb: わかる
    class: godan
    meaning: { en: "to understand" }
    skip: [potential, imperative]
`

func TestParseVerbListValid(t *testing.T) {
	l, problems := ParseVerbList("v.yaml", []byte(validVerbs))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if l.ID != "v.yaml" || l.Title != "Test verbs" || l.Level != "N5" || l.DefaultLanguage != "en" || len(l.Verbs) != 5 {
		t.Fatalf("header or count wrong: %+v", l)
	}
	want := Verb{ID: "verb-kaeru", Verb: "帰[かえ]る", Class: "godan", Level: "N4",
		Meaning: LangMap{{"en", "to go home"}}, Tags: []string{"movement"}, Skip: []string{}, Line: 10}
	if !reflect.DeepEqual(l.Verbs[1], want) {
		t.Fatalf("got  %+v\nwant %+v", l.Verbs[1], want)
	}
	if l.Verbs[0].Level != "N5" {
		t.Errorf("default level not applied: %q", l.Verbs[0].Level)
	}
	if got := l.Verbs[4].Skip; !reflect.DeepEqual(got, []string{"potential", "imperative"}) {
		t.Errorf("skip = %v", got)
	}
}

func TestCheckVerb(t *testing.T) {
	tests := []struct {
		verb, class, wantErr string
	}{
		{"食[た]べる", "ichidan", ""},
		{"見[み]る", "ichidan", ""},
		{"いる", "ichidan", ""},
		{"帰[かえ]る", "godan", ""},
		{"書[か]く", "godan", ""},
		{"する", "suru", ""},
		{"勉強[べんきょう]する", "suru", ""},
		{"来[く]る", "kuru", ""},
		{"くる", "kuru", ""},
		{"持[も]って来[く]る", "kuru", ""},
		{"食べる", "ichidan", "every kanji needs a reading"},
		{"書[か]く", "ichidan", "class ichidan"},
		{"分[わ]かる", "ichidan", "class ichidan"},
		{"勉強[べんきょう]", "suru", "class suru"},
		{"来る[くる]", "kuru", "furigana"},
		{"持[も]って来[く]る", "godan", ""},
		{"持来[もちく]る", "kuru", "class kuru"},
		{"持来[く]る", "kuru", "own reading"},
		{"食[た]べ", "godan", "class godan"},
		{"たべるa", "godan", "only kanji"},
	}
	for _, tt := range tests {
		t.Run(tt.verb+"/"+tt.class, func(t *testing.T) {
			var err error
			if e := CheckFurigana(tt.verb); e != nil {
				err = e
			} else {
				err = checkVerb(tt.verb, tt.class)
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

func TestParseVerbListProblems(t *testing.T) {
	// Flow mappings need the furigana quoted: [ and ] are YAML syntax there.
	tests := []struct {
		name, yaml, want string
		keep             int // verbs kept; -1: whole file skipped
	}{
		{"bad class", "schema: 1\ntitle: t\nlevel: N5\ndefault_language: en\nverbs:\n  - { id: abc, verb: 書[か]く, class: strong, meaning: { en: x } }\n  - { id: abd, verb: 書[か]く, class: godan, meaning: { en: x } }\n", "unknown class", 1},
		{"unknown skip", "schema: 1\ntitle: t\nlevel: N5\ndefault_language: en\nverbs:\n  - { id: abc, verb: 書[か]く, class: godan, meaning: { en: x }, skip: [future] }\n", "unknown form", 0},
		{"no level", "schema: 1\ntitle: t\ndefault_language: en\nverbs:\n  - { id: abc, verb: 書[か]く, class: godan, meaning: { en: x } }\n", "missing level", 0},
		{"missing meaning", "schema: 1\ntitle: t\nlevel: N5\ndefault_language: en\nverbs:\n  - { id: abc, verb: 書[か]く, class: godan }\n", `missing required field "meaning"`, 0},
		{"bad header", "schema: 2\ntitle: t\nlevel: N5\ndefault_language: en\nverbs:\n  - { id: abc, verb: 書[か]く, class: godan, meaning: { en: x } }\n", "unsupported schema", -1},
		{"empty verbs", "schema: 1\ntitle: t\nlevel: N5\ndefault_language: en\nverbs: []\n", "verbs is empty", -1},
		{"unknown field", "schema: 1\ntitle: t\nlevel: N5\ndefault_language: en\nverbs:\n  - { id: abc, verb: 書[か]く, class: godan, meaning: { en: x }, reading: かく }\n", "reading", 0},
		{"syntax", "schema: 1\nverbs: [\n", "YAML syntax error", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, problems := ParseVerbList("v.yaml", []byte(quoteVerbs(tt.yaml)))
			if len(problems) == 0 || !strings.Contains(problems[0].Message, tt.want) {
				t.Fatalf("problems %v, want one containing %q", problems, tt.want)
			}
			if tt.keep < 0 {
				if l != nil {
					t.Fatalf("want file skipped, got %d verbs", len(l.Verbs))
				}
				return
			}
			if l == nil || len(l.Verbs) != tt.keep {
				t.Fatalf("want %d verbs kept, got %+v", tt.keep, l)
			}
		})
	}
}

// quoteVerbs quotes "verb: X," values in flow mappings.
func quoteVerbs(s string) string {
	return regexp.MustCompile(`verb: ([^,"]+),`).ReplaceAllString(s, `verb: "$1",`)
}

func TestLoadVerbs(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.yaml", validVerbs)
	write("b.yaml", quoteVerbs("schema: 1\ntitle: b\nlevel: N4\ndefault_language: en\nverbs:\n  - { id: verb-taberu, verb: 食[た]べる, class: ichidan, meaning: { en: x } }\n  - { id: verb-new, verb: 書[か]く, class: godan, meaning: { en: x } }\n"))
	write("broken.yaml", "schema: [\n")
	write("notes.txt", "ignored")

	v := LoadWords(dir, filepath.Join(dir, "no-adjectives")).Verbs
	if len(v.Lists) != 2 || len(v.Lists[1].Verbs) != 1 || v.Lists[1].Verbs[0].ID != "verb-new" {
		t.Fatalf("lists: %+v", v.Lists)
	}
	var msgs []string
	for _, p := range v.Problems {
		msgs = append(msgs, p.String())
	}
	all := strings.Join(msgs, "\n")
	for _, want := range []string{`verbs/b.yaml:6: duplicate id "verb-taberu" (first used in a.yaml line 6)`, "verbs/broken.yaml"} {
		if !strings.Contains(all, want) {
			t.Errorf("problems lack %q:\n%s", want, all)
		}
	}

	if got := LoadWords(filepath.Join(dir, "missing"), filepath.Join(dir, "missing")).Verbs; len(got.Problems) != 0 || len(got.Lists) != 0 {
		t.Errorf("missing folder: %+v", got)
	}
}

// The form keys are listed in docs/verb-format.md; web/src/lib/conjugation
// checks the same table, so Go and TypeScript stay in step.
func TestVerbFormsMatchDocs(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "verb-format.md"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range regexp.MustCompile("(?m)^\\| `([a-z_]+)` \\| N[1-5] \\|").FindAllStringSubmatch(string(doc), -1) {
		got = append(got, m[1])
	}
	if !reflect.DeepEqual(got, VerbForms) {
		t.Fatalf("docs/verb-format.md forms\n%v\nVerbForms\n%v", got, VerbForms)
	}
}

// TestSampleVerbs loads only the shipped sample list; other lists in
// data/verbs are the user's.
func TestSampleVerbs(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "data", "verbs", "sample-verbs.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	l, problems := ParseVerbList("sample-verbs.yaml", data)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	classes := map[string]bool{}
	for _, v := range l.Verbs {
		classes[v.Class] = true
	}
	for _, c := range VerbClasses {
		if !classes[c] {
			t.Errorf("sample has no %s verb", c)
		}
	}
}
