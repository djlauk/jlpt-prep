package content

import (
	"encoding/json"
	"strings"
	"testing"
)

const header = `schema: 1
title: Test
level: N4
default_language: en
`

func parse(t *testing.T, src string, opts ParseOptions) (*Set, []Problem) {
	t.Helper()
	return ParseSet("test.yaml", []byte(src), opts)
}

// ids returns the IDs of all loaded items: single questions, then each
// group followed by its questions.
func ids(s *Set) []string {
	if s == nil {
		return nil
	}
	var out []string
	for _, q := range s.Questions {
		out = append(out, q.ID)
	}
	for _, g := range s.Groups {
		out = append(out, g.ID)
		for _, q := range g.Questions {
			out = append(out, q.ID)
		}
	}
	return out
}

func TestParseValidSet(t *testing.T) {
	src := header + `section: grammar
questions:
  - id: q-choice
    prompt: "雨[あめ]が＿＿＿。"
    options: ["ふる", "ふって", "ふった", "ふれば"]
    answer: 2
    explanation: { en: "English", de: "Deutsch" }
    tags: [rain]
    reference: https://example.com
  - id: q-order
    format: ordering
    before: "わたしは"
    tokens: ["毎日[まいにち]", "日本語[にほんご]を", "勉強[べんきょう]して", "います"]
    after: "。"
    alternatives:
      - ["日本語[にほんご]を", "毎日[まいにち]", "勉強[べんきょう]して", "います"]
  - id: q-vocab
    section: vocabulary
    level: N5
    prompt: "x"
    options: [1, 2, 3]
    answer: 3
    shuffle: false
groups:
  - id: g-listen
    section: listening
    audio: { file: a.mp3, transcript: "男[おとこ]の人[ひと]" }
    image: { file: map.png, alt: { de: "Karte", en: "Map" } }
    questions:
      - id: q-listen-1
        options: ["A", "B", "C", "D"]
        answer: 4
      - id: q-listen-2
        prompt: "どれですか。"
        options: ["A", "B", "C"]
        answer: 1
        shuffle: true
`
	s, problems := parse(t, src, ParseOptions{MediaExists: func(string) bool { return true }})
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	want := []string{"q-choice", "q-order", "q-vocab", "g-listen", "q-listen-1", "q-listen-2"}
	if got := ids(s); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("ids = %v, want %v", got, want)
	}
	if s.ID != "test.yaml" || s.Title != "Test" || s.DefaultLanguage != "en" || s.QuestionCount() != 5 {
		t.Errorf("set header = %+v", s)
	}

	choice, order, vocab := s.Questions[0], s.Questions[1], s.Questions[2]
	if choice.Section != SectionGrammar || choice.Level != "N4" || choice.Format != FormatChoice || !choice.Shuffle || choice.Answer != 2 {
		t.Errorf("choice = %+v", choice)
	}
	if choice.Line != 7 {
		t.Errorf("choice line = %d, want 7", choice.Line)
	}
	if order.Format != FormatOrdering || len(order.Tokens) != 4 || len(order.Alternatives) != 1 || order.Before != "わたしは" {
		t.Errorf("ordering = %+v", order)
	}
	if vocab.Section != SectionVocabulary || vocab.Level != "N5" || vocab.Shuffle || vocab.Options[2] != "3" {
		t.Errorf("vocab = %+v", vocab)
	}
	g := s.Groups[0]
	if g.Section != SectionListening || g.Audio.File != "a.mp3" || g.Image.Alt[0].Lang != "de" {
		t.Errorf("group = %+v", g)
	}
	if g.Questions[0].Section != SectionListening || g.Questions[0].Shuffle {
		t.Errorf("listening default shuffle must be false: %+v", g.Questions[0])
	}
	if !g.Questions[1].Shuffle {
		t.Errorf("explicit shuffle: true ignored")
	}
}

func TestLangMapJSONKeepsOrder(t *testing.T) {
	m := LangMap{{"de", "B"}, {"en", "A"}, {"ja", `"x"`}}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(b), `{"de":"B","en":"A","ja":"\"x\""}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

type wantProblem struct {
	line int
	msg  string // substring
}

func TestParseErrors(t *testing.T) {
	q := func(lines string) string { return header + "section: grammar\nquestions:\n" + lines }
	tests := []struct {
		name   string
		src    string
		loaded []string // IDs still loaded; nil means file skipped
		want   []wantProblem
	}{
		{
			name: "yaml syntax error",
			src:  header + "questions:\n  - id: a\n   bad: [\n",
			want: []wantProblem{{0, "YAML syntax error"}},
		},
		{
			name: "empty file",
			src:  "",
			want: []wantProblem{{0, "file is empty"}},
		},
		{
			name: "root not a mapping",
			src:  "- a\n- b\n",
			want: []wantProblem{{1, "set must be a mapping"}},
		},
		{
			name: "missing set fields skip the file",
			src:  "questions: []\n",
			want: []wantProblem{
				{1, `missing required field "schema"`},
				{1, `missing required field "title"`},
				{1, `missing required field "level"`},
				{1, `missing required field "default_language"`},
			},
		},
		{
			name: "bad set fields skip the file but questions are still checked",
			src: `schema: 2
title: T
level: N7
default_language: jp
section: kanji
extra: 1
questions:
  - id: ok-1
    prompt: x
    options: [a, b, c]
    answer: 9
`,
			want: []wantProblem{
				{1, "unsupported schema 2"},
				{3, `unknown level "N7"`},
				{4, `unknown language code "jp"`},
				{4, "Japanese is ja"},
				{5, `unknown section "kanji"`},
				{6, `unknown field "extra" in set`},
				{11, "answer 9 is out of range"},
			},
		},
		{
			name: "no questions",
			src:  header,
			want: []wantProblem{{1, "set contains no questions"}},
		},
		{
			name: "bad question is dropped, others stay",
			src: q(`  - id: good-1
    prompt: x
    options: [a, b, c, d]
    answer: 1
  - id: bad-1
    prompt: x
    options: [a, b, c, d]
    anwser: 1
  - id: good-2
    prompt: x
    options: [a, b, c]
    answer: 3
`),
			loaded: []string{"good-1", "good-2"},
			want: []wantProblem{
				{14, `unknown field "anwser"`},
				{11, `missing required field "answer"`},
			},
		},
		{
			name: "option count and duplicates",
			src: q(`  - id: two-opts
    prompt: x
    options: [a, b]
    answer: 1
  - id: five-opts
    prompt: x
    options: [a, b, c, d, e]
    answer: 1
  - id: dup-opts
    prompt: x
    options: [a, b, a, c]
    answer: 1
  - id: empty-opt
    prompt: x
    options: [a, "", c]
    answer: 0
`),
			loaded: []string{},
			want: []wantProblem{
				{9, "needs 3 or 4 options, has 2"},
				{13, "needs 3 or 4 options, has 5"},
				{17, `"a" appears twice`},
				{21, "option 2 must not be empty"},
				{22, "answer 0 is out of range"},
			},
		},
		{
			name: "field types",
			src: q(`  - id: types
    prompt: true
    options: "a, b, c"
    answer: "1"
    shuffle: yes
    explanation: "text"
    tags: [ok, ""]
`),
			loaded: []string{},
			want: []wantProblem{
				{8, `prompt must be a text value, got "true" (quote it)`},
				{9, "option must be a list"},
				{10, "answer must be a whole number"},
				{11, "shuffle must be true or false"},
				{12, "explanation must map language codes to text"},
				{13, "tag must not be empty"},
			},
		},
		{
			name: "ids",
			src: q(`  - prompt: x
    options: [a, b, c]
    answer: 1
  - id: "a b"
    prompt: x
    options: [a, b, c]
    answer: 1
  - id: -abc
    prompt: x
    options: [a, b, c]
    answer: 1
`),
			loaded: []string{},
			want: []wantProblem{
				{7, `missing required field "id"`},
				{10, `invalid id "a b"`},
				{14, `invalid id "-abc"`},
			},
		},
		{
			name: "languages",
			src: q(`  - id: langs
    prompt: x
    options: [a, b, c]
    answer: 1
    explanation:
      en: ok
      jp: nope
      en: again
`),
			loaded: []string{},
			want: []wantProblem{
				{13, `unknown language code "jp" in explanation`},
				{14, `duplicate language "en"`},
			},
		},
		{
			name: "furigana errors carry the line",
			src: q(`  - id: furi
    prompt: "ひらがな[ひらがな]"
    options: ["漢字[kanji]", "b", "c"]
    answer: 1
    explanation: { en: "漢字[かんじ" }
`),
			loaded: []string{},
			want: []wantProblem{
				{8, "prompt: furigana"},
				{9, "option 1: furigana reading"},
				{11, "explanation.en: furigana"},
			},
		},
		{
			name: "missing section and prompt",
			src: header + `questions:
  - id: nosec
    options: [a, b, c]
    answer: 1
`,
			loaded: []string{},
			want: []wantProblem{
				{6, "missing section"},
				{6, `missing required field "prompt"`},
			},
		},
		{
			name: "ordering rules",
			src: q(`  - id: ord-mixed
    format: ordering
    tokens: [a, b]
    options: [a, b, c]
    answer: 1
  - id: ord-few
    format: ordering
    tokens: [a]
  - id: ord-alt
    format: ordering
    tokens: [a, b, c]
    alternatives:
      - [b, a, c]
      - [a, b, c]
      - [b, a, c]
      - [a, b]
      - [a, b, d]
  - id: choice-tokens
    prompt: x
    options: [a, b, c]
    answer: 1
    tokens: [a, b]
  - id: bad-format
    format: sort
    prompt: x
    options: [a, b, c]
    answer: 1
`),
			loaded: []string{},
			want: []wantProblem{
				{10, `field "options" is not allowed with format: ordering`},
				{11, `field "answer" is not allowed with format: ordering`},
				{14, "needs 2 to 8 tokens, has 1"},
				{20, "alternative 2 repeats"},
				{21, "alternative 3 repeats"},
				{22, "alternative 4 must use exactly the same tokens"},
				{23, "alternative 5 must use exactly the same tokens"},
				{28, `field "tokens" is only allowed with format: ordering`},
				{30, `unknown format "sort"`},
			},
		},
		{
			name: "media",
			src: q(`  - id: media
    prompt: x
    options: [a, b, c]
    answer: 1
    image: { file: ../x.png }
    audio: { file: a.wav }
  - id: media2
    prompt: x
    options: [a, b, c]
    answer: 1
    image: { file: missing.png }
    audio: { transcript: x }
  - id: media3
    prompt: x
    options: [a, b, c]
    answer: 1
    image: { file: a.mp3 }
`),
			loaded: []string{},
			want: []wantProblem{
				{11, "use the file name only"},
				{12, `invalid audio file name "a.wav"`},
				{17, `image file "missing.png" not found in media/`},
				{18, `missing required field "file"`},
				{23, `invalid image file name "a.mp3"`},
			},
		},
		{
			name: "group header error drops the group",
			src: header + `groups:
  - id: g-bad
    section: reading
    questions:
      - id: q-in-bad
        prompt: x
        options: [a, b, c]
        answer: 1
  - id: g-good
    section: reading
    text: "本文[ほんぶん]"
    questions:
      - id: q-ok
        prompt: x
        options: [a, b, c]
        answer: 1
      - id: q-sec
        section: grammar
        level: N5
        prompt: x
        options: [a, b, c]
        answer: 1
  - id: g-empty
    section: reading
    text: x
    questions: []
  - id: g-allbad
    text: x
    section: reading
    questions:
      - id: q-allbad
        options: [a, b, c]
        answer: 1
`,
			loaded: []string{"g-good", "q-ok"},
			want: []wantProblem{
				{6, "group needs at least one of text, image, audio"},
				{22, "section is not allowed on a question inside a group"},
				{23, "level is not allowed on a question inside a group"},
				{30, "group has no questions"},
				{35, `missing required field "prompt"`},
			},
		},
	}
	media := func(name string) bool { return name != "missing.png" }
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, problems := parse(t, tt.src, ParseOptions{MediaExists: media})
			if tt.loaded == nil {
				if s != nil {
					t.Errorf("file should be skipped, loaded %v", ids(s))
				}
			} else {
				if s == nil {
					t.Fatalf("file skipped, want %v loaded; problems: %v", tt.loaded, problems)
				}
				if got := ids(s); strings.Join(got, ",") != strings.Join(tt.loaded, ",") {
					t.Errorf("loaded %v, want %v", got, tt.loaded)
				}
			}
			for _, w := range tt.want {
				if !hasProblem(problems, w) {
					t.Errorf("missing problem line %d %q", w.line, w.msg)
				}
			}
			if len(problems) != len(tt.want) {
				t.Errorf("got %d problems, want %d:", len(problems), len(tt.want))
				for _, p := range problems {
					t.Logf("  %s", p)
				}
			}
			for _, p := range problems {
				if p.File != "test.yaml" {
					t.Errorf("problem file = %q", p.File)
				}
			}
		})
	}
}

func hasProblem(ps []Problem, w wantProblem) bool {
	for _, p := range ps {
		if (w.line == 0 || p.Line == w.line) && strings.Contains(p.Message, w.msg) {
			return true
		}
	}
	return false
}

func TestParseYAMLSyntaxLine(t *testing.T) {
	_, problems := parse(t, header+"questions:\n  - id: a\n    prompt: \"unterminated\n", ParseOptions{})
	if len(problems) != 1 || problems[0].Line == 0 {
		t.Fatalf("want one syntax problem with a line, got %v", problems)
	}
}
