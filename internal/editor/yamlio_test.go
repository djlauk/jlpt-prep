package editor

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func readSample(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "data", "sets", "sample-n4.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return []byte(strings.ReplaceAll(string(data), "\r\n", "\n")) // git may check out CRLF
}

// The shipped sample is hand-formatted. Parsing and encoding it unchanged
// must give back the same bytes: comments, quoting, key order, flow lists,
// literal blocks, and blank lines all survive.
func TestRoundTripSampleIsByteIdentical(t *testing.T) {
	data := readSample(t)
	doc, err := parseDoc(data)
	if err != nil {
		t.Fatal(err)
	}
	out, err := encodeDoc(doc)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(data) {
		t.Fatalf("round trip changed the file:\n%s", diffLines(string(data), string(out)))
	}
}

func diffLines(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	var sb strings.Builder
	for i := 0; i < max(len(al), len(bl)); i++ {
		var x, y string
		if i < len(al) {
			x = al[i]
		}
		if i < len(bl) {
			y = bl[i]
		}
		if x != y {
			sb.WriteString("line " + strconv.Itoa(i+1) + ":\n  want " + x + "\n  got  " + y + "\n")
		}
	}
	return sb.String()
}

func itoa(i int) string { return strings.TrimSpace(strings.Repeat(" ", 0) + fmtInt(i)) }

func fmtInt(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return fmtInt(i/10) + string(rune('0'+i%10))
}

func TestAddBlankLines(t *testing.T) {
	in := "schema: 1\ntitle: x\nquestions:\n  # first\n  - id: a\n    tags: [x]\n  # second\n  - id: b\n    options:\n      - y\ngroups:\n  - id: g\n    questions:\n      - id: c\n      - id: d\n"
	want := "schema: 1\ntitle: x\n\nquestions:\n  # first\n  - id: a\n    tags: [x]\n\n  # second\n  - id: b\n    options:\n      - y\n\ngroups:\n  - id: g\n    questions:\n      - id: c\n      - id: d\n"
	if got := string(addBlankLines([]byte(in))); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	// Idempotent: existing blank lines are not doubled.
	if got := string(addBlankLines([]byte(want))); got != want {
		t.Fatalf("not idempotent:\n%s", got)
	}
}

func TestJSONNodeStyles(t *testing.T) {
	n, err := jsonNode([]byte(`{"prompt":"雨[あめ]が＿＿＿。","answer":2,"shuffle":false,"options":["a","b","c"],` +
		`"text":"line 1\nline 2","explanation":{"en":"E","de":"D"},"long":["` + strings.Repeat("x", 30) + `","` + strings.Repeat("y", 30) + `"]}`))
	if err != nil {
		t.Fatal(err)
	}
	doc := wrapDoc(n)
	out, err := encodeDoc(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := `prompt: "雨[あめ]が＿＿＿。"
answer: 2
shuffle: false
options: ["a", "b", "c"]
text: |-
  line 1
  line 2
explanation:
  en: "E"
  de: "D"
long:
  - "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
  - "yyyyyyyyyyyyyyyyyyyyyyyyyyyyyy"
`
	if string(out) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
}

func TestJSONNodeRejectsYAML(t *testing.T) {
	for _, in := range []string{"a: 1", "{a: 1}", "", "[1,"} {
		if _, err := jsonNode([]byte(in)); err == nil {
			t.Errorf("%q: want error", in)
		}
	}
}

func TestNodeJSONKeepsOrderAndTypes(t *testing.T) {
	doc, err := parseDoc([]byte("b: 1\na: \"x\"\nc: true\nd: ~\ne: [1, \"2\"]\nf:\n  de: D\n  en: E\ng: 1.5\nh: 010x\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(nodeJSON(doc.Content[0]))
	want := `{"b":1,"a":"x","c":true,"d":null,"e":[1,"2"],"f":{"de":"D","en":"E"},"g":1.5,"h":"010x"}`
	if got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}

func TestMergeKeepsCommentsAndStyle(t *testing.T) {
	doc, err := parseDoc([]byte(`q:
  id: a
  # about the prompt
  prompt: 'single'
  options: [x, y, z] # short
  answer: 1
  tags: [t]
`))
	if err != nil {
		t.Fatal(err)
	}
	old := mapGet(doc.Content[0], "q")
	nw, err := jsonNode([]byte(`{"id":"a","prompt":"changed","options":["x","y","w"],"answer":1,"explanation":{"en":"E"}}`))
	if err != nil {
		t.Fatal(err)
	}
	mapSet(doc.Content[0], "q", merge(old, nw))
	out, err := encodeDoc(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := `q:
  id: a
  # about the prompt
  prompt: 'changed'
  options: [x, y, w] # short
  answer: 1
  explanation:
    en: "E"
`
	if string(out) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
}

func TestMergeFlowEmptyListBecomesBlockForMappings(t *testing.T) {
	doc, err := parseDoc([]byte("questions: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	nw, err := jsonNode([]byte(`[{"id":"a"}]`))
	if err != nil {
		t.Fatal(err)
	}
	mapSet(doc.Content[0], "questions", merge(mapGet(doc.Content[0], "questions"), nw))
	out, err := encodeDoc(doc)
	if err != nil {
		t.Fatal(err)
	}
	if want := "questions:\n  - id: \"a\"\n"; string(out) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
}

func TestMergeAppendedListItemTakesNeighbourStyle(t *testing.T) {
	doc, err := parseDoc([]byte("tags: [a, b]\nopts: [\"x\"]\nempty: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	root := doc.Content[0]
	for key, body := range map[string]string{"tags": `["a","b","c: d","e"]`, "opts": `["x","y"]`, "empty": `["n"]`} {
		nw, err := jsonNode([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		mapSet(root, key, merge(mapGet(root, key), nw))
	}
	out, err := encodeDoc(doc)
	if err != nil {
		t.Fatal(err)
	}
	// "c: d" needs quotes in a flow list; the encoder adds them.
	want := "tags: [a, b, 'c: d', e]\nopts: [\"x\", \"y\"]\nempty: [\"n\"]\n"
	if string(out) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
}
