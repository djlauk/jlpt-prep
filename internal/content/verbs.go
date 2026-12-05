package content

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Verb classes (docs/verb-format.md).
const (
	ClassIchidan = "ichidan"
	ClassGodan   = "godan"
	ClassSuru    = "suru"
	ClassKuru    = "kuru"
)

// VerbClasses lists the valid classes.
var VerbClasses = []string{ClassIchidan, ClassGodan, ClassSuru, ClassKuru}

// VerbForms lists the conjugation form keys in drill order. It mirrors
// FORMS in web/src/lib/conjugation/forms.ts; a test there checks the copy in
// docs/verb-format.md, a test here checks the same doc.
var VerbForms = []string{
	"masu", "masen", "mashita", "masen_deshita", "nai", "ta", "nakatta", "te", "tai", "mashou",
	"potential", "volitional", "imperative", "ba", "tara", "passive", "causative", "causative_passive", "naide",
}

// VerbList is one loaded verb list. ID is the file name.
type VerbList struct {
	ID              string `json:"id"`
	Schema          int    `json:"schema"`
	Title           string `json:"title"`
	Level           string `json:"level"`
	DefaultLanguage string `json:"defaultLanguage"`
	Verbs           []Verb `json:"verbs"`
}

// Verb is one verb of a list.
type Verb struct {
	ID      string   `json:"id"`
	Verb    string   `json:"verb"` // dictionary form with furigana, 食[た]べる
	Class   string   `json:"class"`
	Level   string   `json:"level"` // the list's level unless set
	Meaning LangMap  `json:"meaning"`
	Tags    []string `json:"tags"`
	Skip    []string `json:"skip"` // forms not drilled for this verb
	Line    int      `json:"-"`
}

// VerbProblemPrefix marks verb list problems among set problems in the UI.
const VerbProblemPrefix = "verbs/"

// Verbs is the result of loading all verb lists.
type Verbs struct {
	Lists    []*VerbList `json:"lists"`
	Problems []Problem   `json:"problems"` // File is "verbs/<name>"
	LoadedAt time.Time   `json:"loadedAt"`
}

// LoadVerbs reads all verb lists from dir in name order. It never fails:
// unreadable directories and files become problems. A verb ID used twice
// keeps its first occurrence. Files are only read.
func LoadVerbs(dir string) *Verbs {
	out := &Verbs{Lists: []*VerbList{}, Problems: []Problem{}, LoadedAt: time.Now()}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			out.Problems = append(out.Problems, Problem{File: VerbProblemPrefix, Message: "cannot read verbs folder: " + err.Error()})
		}
		return out
	}
	type firstUse struct {
		file string
		line int
	}
	seen := map[string]firstUse{}
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !IsSetFile(name) {
			continue
		}
		data, err := readLimited(filepath.Join(dir, name))
		if err != nil {
			out.Problems = append(out.Problems, Problem{File: VerbProblemPrefix + name, Message: err.Error()})
			continue
		}
		list, problems := ParseVerbList(name, data)
		for _, pr := range problems {
			pr.File = VerbProblemPrefix + pr.File
			out.Problems = append(out.Problems, pr)
		}
		if list == nil {
			continue
		}
		kept := list.Verbs[:0]
		for _, v := range list.Verbs {
			if f, dup := seen[v.ID]; dup {
				out.Problems = append(out.Problems, Problem{File: VerbProblemPrefix + name, Line: v.Line,
					Message: fmt.Sprintf("duplicate id %q (first used in %s line %d); skipped", v.ID, f.file, f.line)})
				continue
			}
			seen[v.ID] = firstUse{name, v.Line}
			kept = append(kept, v)
		}
		list.Verbs = kept
		out.Lists = append(out.Lists, list)
	}
	return out
}

// VerbStore holds the current verb lists and reloads them on request. Safe
// for concurrent use.
type VerbStore struct {
	dir   string
	mu    sync.RWMutex
	verbs *Verbs
}

// NewVerbStore loads the verb lists from dir.
func NewVerbStore(dir string) *VerbStore {
	s := &VerbStore{dir: dir}
	s.Reload()
	return s
}

// Verbs returns the current lists. Callers must not modify them.
func (s *VerbStore) Verbs() *Verbs {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.verbs
}

// Reload reads all verb lists again.
func (s *VerbStore) Reload() *Verbs {
	v := LoadVerbs(s.dir)
	s.mu.Lock()
	s.verbs = v
	s.mu.Unlock()
	return v
}

// ParseVerbList parses and validates one verb list. A broken header skips
// the file (nil list); a broken verb skips only that verb.
func ParseVerbList(file string, data []byte) (*VerbList, []Problem) {
	p := &parser{r: reporter{file: file}}
	l := p.verbList(data)
	if l != nil {
		l.ID = file
	}
	return l, p.r.problems
}

func (p *parser) verbList(data []byte) *VerbList {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		p.syntaxError(err)
		return nil
	}
	if len(doc.Content) == 0 || isNull(deref(doc.Content[0])) {
		p.r.add(0, "file is empty")
		return nil
	}
	root := deref(doc.Content[0])
	start := p.r.mark()
	f, ok := p.r.fields(root, "verb list", "schema", "title", "level", "default_language", "verbs")
	if !ok && f == nil {
		return nil
	}
	l := &VerbList{Verbs: []Verb{}}
	if n := p.required(f, root, "schema"); n != nil {
		if v, ok := p.r.integer(n, "schema"); ok {
			if v != SchemaVersion {
				p.r.add(n.Line, "unsupported schema %d (supported: %d)", v, SchemaVersion)
			}
			l.Schema = v
		}
	}
	if n := p.required(f, root, "title"); n != nil {
		l.Title, _ = p.r.text(n, "title")
	}
	if n := f["level"]; n != nil {
		l.Level, _ = p.level(n)
	}
	if n := p.required(f, root, "default_language"); n != nil {
		l.DefaultLanguage, _ = p.language(n, "default_language")
	}
	if p.r.failedSince(start) {
		return nil
	}
	n := p.required(f, root, "verbs")
	if n == nil {
		return nil
	}
	items, ok := p.r.seq(n, "verbs")
	if !ok {
		return nil
	}
	if len(items) == 0 {
		p.r.add(n.Line, "verbs is empty")
		return nil
	}
	for _, it := range items {
		if v, ok := p.verb(it, l.Level); ok {
			l.Verbs = append(l.Verbs, v)
		}
	}
	return l
}

func (p *parser) verb(n *yaml.Node, level string) (Verb, bool) {
	start := p.r.mark()
	f, ok := p.r.fields(n, "verb", "id", "verb", "class", "level", "meaning", "tags", "skip")
	if !ok && f == nil {
		return Verb{}, false
	}
	v := Verb{Line: n.Line, Level: level, Tags: []string{}, Skip: []string{}}
	if x := p.required(f, n, "id"); x != nil {
		v.ID, _ = p.id(x)
	}
	if x := f["level"]; x != nil {
		v.Level, _ = p.level(x)
	} else if level == "" {
		p.r.add(n.Line, "missing level (set it on the verb or for the whole list)")
	}
	if x := p.required(f, n, "class"); x != nil {
		if c, ok := p.r.plain(x, "class"); ok {
			if !contains(VerbClasses, c) {
				p.r.add(x.Line, "unknown class %q (use one of: %s)", c, strings.Join(VerbClasses, ", "))
			} else {
				v.Class = c
			}
		}
	}
	if x := p.required(f, n, "verb"); x != nil {
		if s, ok := p.r.text(x, "verb"); ok {
			if err := CheckFurigana(s); err != nil {
				p.r.add(x.Line, "%v", err)
			} else if v.Class != "" {
				if err := checkVerb(s, v.Class); err != nil {
					p.r.add(x.Line, "%v", err)
				}
			}
			v.Verb = s
		}
	}
	if x := p.required(f, n, "meaning"); x != nil {
		v.Meaning, _ = p.langMap(deref(x), "meaning")
	}
	if x := f["tags"]; x != nil {
		v.Tags, _ = p.tags(x)
	}
	if x := f["skip"]; x != nil {
		if items, ok := p.r.seq(x, "skip"); ok {
			for _, it := range items {
				form, ok := p.r.plain(it, "skip")
				if !ok {
					continue
				}
				if !contains(VerbForms, form) {
					p.r.add(it.Line, "unknown form %q in skip (use: %s)", form, strings.Join(VerbForms, ", "))
					continue
				}
				v.Skip = append(v.Skip, form)
			}
		}
	}
	return v, !p.r.failedSince(start)
}

// checkVerb checks a dictionary form against its class. Every kanji needs a
// reading, so the drill can accept answers in kana.
func checkVerb(s, class string) error {
	for _, seg := range splitFurigana(s) {
		if seg.reading == "" {
			for _, r := range seg.base {
				if IsKanji(r) {
					return fmt.Errorf("verb %q: every kanji needs a reading, e.g. 食[た]べる", s)
				}
			}
		}
	}
	reading := []rune(ReadingText(s))
	for _, r := range reading {
		if !IsKana(r) || r == 'ー' {
			return fmt.Errorf("verb %q: only kanji with reading and kana are allowed", s)
		}
	}
	plain := PlainText(s)
	switch class {
	case ClassSuru:
		if !strings.HasSuffix(plain, "する") {
			return fmt.Errorf("verb %q: class suru needs a verb ending in する", s)
		}
	case ClassKuru:
		segs := splitFurigana(s)
		last := segs[len(segs)-1]
		kanjiKuru := len(segs) >= 2 && last.reading == "" && last.base == "る" &&
			segs[len(segs)-2].reading == "く" && strings.HasSuffix(segs[len(segs)-2].base, "来")
		if !kanjiKuru && !strings.HasSuffix(plain, "くる") {
			return fmt.Errorf("verb %q: class kuru needs a verb ending in 来[く]る or くる", s)
		}
		if kanjiKuru && segs[len(segs)-2].base != "来" {
			return fmt.Errorf("verb %q: give 来 its own reading, e.g. 持[も]って来[く]る", s)
		}
	case ClassIchidan:
		n := len(reading)
		if n < 2 || reading[n-1] != 'る' || !strings.ContainsRune("いきぎしじちぢにひびぴみりえけげせぜてでねへべぺめれ", reading[n-2]) {
			return fmt.Errorf("verb %q: class ichidan needs a verb ending in an i- or e-sound plus る (いる, える)", s)
		}
	case ClassGodan:
		if !strings.ContainsRune("うくぐすつぬぶむる", reading[len(reading)-1]) {
			return fmt.Errorf("verb %q: class godan needs a verb ending in う, く, ぐ, す, つ, ぬ, ぶ, む, or る", s)
		}
	}
	if !strings.ContainsRune("うくぐすつぬぶむる", reading[len(reading)-1]) || len(plain) == 0 {
		return fmt.Errorf("verb %q: not a dictionary form", s)
	}
	return nil
}
