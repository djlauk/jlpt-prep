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

// Word lists feed the conjugation drill: verbs (verb-format.md) and
// adjectives (adjective-format.md). Both share one format; a wordKind holds
// what differs.
type wordKind struct {
	noun    string // YAML key of an entry's text and its name in messages: "verb"
	plural  string // YAML key of the entries and the problem prefix: "verbs"
	classes []string
	forms   []string // keys allowed in skip
	check   func(text, class string) error
}

// word is one parsed entry of either kind.
type word struct {
	id, text, class, level string
	meaning                LangMap
	tags, skip             []string
	line                   int
}

type wordList struct {
	schema                 int
	title, level, language string
	words                  []word
}

// Words holds the loaded verb and adjective lists. IDs are unique across both.
type Words struct {
	Verbs      *Verbs
	Adjectives *Adjectives
}

// LoadWords reads the verb lists from verbDir, then the adjective lists from
// adjDir. It never fails; see loadWordDir.
func LoadWords(verbDir, adjDir string) *Words {
	seen := map[string]firstUse{}
	now := time.Now()
	v := &Verbs{Lists: []*VerbList{}, LoadedAt: now}
	v.Problems = loadWordDir(verbDir, verbKind, seen, func(id string, l *wordList) {
		v.Lists = append(v.Lists, verbList(id, l))
	})
	a := &Adjectives{Lists: []*AdjectiveList{}, LoadedAt: now}
	a.Problems = loadWordDir(adjDir, adjectiveKind, seen, func(id string, l *wordList) {
		a.Lists = append(a.Lists, adjectiveList(id, l))
	})
	return &Words{Verbs: v, Adjectives: a}
}

// firstUse is where an ID was first seen. prefix is the kind's folder.
type firstUse struct {
	prefix, file string
	line         int
}

// loadWordDir reads all lists of one kind from dir in name order and hands
// each to add. Unreadable directories and files become problems (File is
// "<plural>/<name>"). An ID seen before, in this kind or another, keeps its
// first occurrence. A missing dir is no problem. Files are only read.
func loadWordDir(dir string, k wordKind, seen map[string]firstUse, add func(id string, l *wordList)) []Problem {
	prefix := k.plural + "/"
	problems := []Problem{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			problems = append(problems, Problem{File: prefix, Message: fmt.Sprintf("cannot read %s folder: %v", k.plural, err)})
		}
		return problems
	}
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !IsSetFile(name) {
			continue
		}
		data, err := readLimited(filepath.Join(dir, name))
		if err != nil {
			problems = append(problems, Problem{File: prefix + name, Message: err.Error()})
			continue
		}
		l, found := parseWordList(name, data, k)
		for _, pr := range found {
			pr.File = prefix + pr.File
			problems = append(problems, pr)
		}
		if l == nil {
			continue
		}
		kept := l.words[:0]
		for _, w := range l.words {
			if f, dup := seen[w.id]; dup {
				where := f.file
				if f.prefix != prefix {
					where = f.prefix + f.file
				}
				problems = append(problems, Problem{File: prefix + name, Line: w.line,
					Message: fmt.Sprintf("duplicate id %q (first used in %s line %d); skipped", w.id, where, f.line)})
				continue
			}
			seen[w.id] = firstUse{prefix, name, w.line}
			kept = append(kept, w)
		}
		l.words = kept
		add(name, l)
	}
	return problems
}

// WordStore holds the current word lists and reloads them on request. Safe
// for concurrent use.
type WordStore struct {
	verbDir, adjDir string
	mu              sync.RWMutex
	words           *Words
}

// NewWordStore loads the verb and adjective lists.
func NewWordStore(verbDir, adjDir string) *WordStore {
	s := &WordStore{verbDir: verbDir, adjDir: adjDir}
	s.Reload()
	return s
}

// Words returns the current lists. Callers must not modify them.
func (s *WordStore) Words() *Words {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.words
}

// Reload reads all lists again.
func (s *WordStore) Reload() *Words {
	w := LoadWords(s.verbDir, s.adjDir)
	s.mu.Lock()
	s.words = w
	s.mu.Unlock()
	return w
}

// parseWordList parses and validates one list. A broken header skips the
// file (nil list); a broken entry skips only that entry.
func parseWordList(file string, data []byte, k wordKind) (*wordList, []Problem) {
	p := &parser{r: reporter{file: file}}
	return p.wordList(data, k), p.r.problems
}

func (p *parser) wordList(data []byte, k wordKind) *wordList {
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
	f, ok := p.r.fields(root, k.noun+" list", "schema", "title", "level", "default_language", k.plural)
	if !ok && f == nil {
		return nil
	}
	l := &wordList{words: []word{}}
	if n := p.required(f, root, "schema"); n != nil {
		if v, ok := p.r.integer(n, "schema"); ok {
			if v != SchemaVersion {
				p.r.add(n.Line, "unsupported schema %d (supported: %d)", v, SchemaVersion)
			}
			l.schema = v
		}
	}
	if n := p.required(f, root, "title"); n != nil {
		l.title, _ = p.r.text(n, "title")
	}
	if n := f["level"]; n != nil {
		l.level, _ = p.level(n)
	}
	if n := p.required(f, root, "default_language"); n != nil {
		l.language, _ = p.language(n, "default_language")
	}
	if p.r.failedSince(start) {
		return nil
	}
	n := p.required(f, root, k.plural)
	if n == nil {
		return nil
	}
	items, ok := p.r.seq(n, k.plural)
	if !ok {
		return nil
	}
	if len(items) == 0 {
		p.r.add(n.Line, "%s is empty", k.plural)
		return nil
	}
	for _, it := range items {
		if w, ok := p.word(it, l.level, k); ok {
			l.words = append(l.words, w)
		}
	}
	return l
}

func (p *parser) word(n *yaml.Node, level string, k wordKind) (word, bool) {
	start := p.r.mark()
	f, ok := p.r.fields(n, k.noun, "id", k.noun, "class", "level", "meaning", "tags", "skip")
	if !ok && f == nil {
		return word{}, false
	}
	w := word{line: n.Line, level: level, tags: []string{}, skip: []string{}}
	if x := p.required(f, n, "id"); x != nil {
		w.id, _ = p.id(x)
	}
	if x := f["level"]; x != nil {
		w.level, _ = p.level(x)
	} else if level == "" {
		p.r.add(n.Line, "missing level (set it on the %s or for the whole list)", k.noun)
	}
	if x := p.required(f, n, "class"); x != nil {
		if c, ok := p.r.plain(x, "class"); ok {
			if !contains(k.classes, c) {
				p.r.add(x.Line, "unknown class %q (use one of: %s)", c, strings.Join(k.classes, ", "))
			} else {
				w.class = c
			}
		}
	}
	if x := p.required(f, n, k.noun); x != nil {
		if s, ok := p.r.text(x, k.noun); ok {
			if err := CheckFurigana(s); err != nil {
				p.r.add(x.Line, "%v", err)
			} else if w.class != "" {
				if err := k.check(s, w.class); err != nil {
					p.r.add(x.Line, "%v", err)
				}
			}
			w.text = s
		}
	}
	if x := p.required(f, n, "meaning"); x != nil {
		w.meaning, _ = p.langMap(deref(x), "meaning")
	}
	if x := f["tags"]; x != nil {
		w.tags, _ = p.tags(x)
	}
	if x := f["skip"]; x != nil {
		if items, ok := p.r.seq(x, "skip"); ok {
			for _, it := range items {
				form, ok := p.r.plain(it, "skip")
				if !ok {
					continue
				}
				if !contains(k.forms, form) {
					p.r.add(it.Line, "unknown form %q in skip (use: %s)", form, strings.Join(k.forms, ", "))
					continue
				}
				w.skip = append(w.skip, form)
			}
		}
	}
	return w, !p.r.failedSince(start)
}

// checkKana checks that every kanji carries a reading, so the drill can
// accept answers in kana, and that the reading is kana only. ー is allowed
// only if long is set (katakana adjectives like クール).
func checkKana(s, noun, example string, long bool) error {
	for _, seg := range splitFurigana(s) {
		if seg.reading == "" {
			for _, r := range seg.base {
				if IsKanji(r) {
					return fmt.Errorf("%s %q: every kanji needs a reading, e.g. %s", noun, s, example)
				}
			}
		}
	}
	for _, r := range ReadingText(s) {
		if !IsKana(r) || (r == 'ー' && !long) {
			return fmt.Errorf("%s %q: only kanji with reading and kana are allowed", noun, s)
		}
	}
	return nil
}
