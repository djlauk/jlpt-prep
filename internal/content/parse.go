package content

import (
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ParseOptions configure ParseSet.
type ParseOptions struct {
	// MediaExists reports whether a media file exists. nil skips the check.
	MediaExists func(name string) bool
}

// ParseSet parses and validates one set file. It returns the valid part of
// the set (nil if the whole file is skipped) and all problems found.
// Duplicate IDs across items are not checked here; see Load.
func ParseSet(file string, data []byte, opts ParseOptions) (*Set, []Problem) {
	p := &parser{r: reporter{file: file}, opts: opts}
	set := p.set(data)
	if set != nil {
		set.ID = file
	}
	return set, p.r.problems
}

type parser struct {
	r    reporter
	opts ParseOptions
}

// scope carries defaults from the set and group down to questions.
type scope struct {
	level, section string
	inGroup        bool
	groupAudio     bool
}

var yamlLine = regexp.MustCompile(`^yaml: line (\d+): `)

func (p *parser) set(data []byte) *Set {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		msg, line := err.Error(), 0
		if m := yamlLine.FindStringSubmatch(msg); m != nil {
			line, _ = strconv.Atoi(m[1])
			msg = msg[len(m[0]):]
		}
		p.r.add(line, "YAML syntax error: %s", strings.TrimPrefix(msg, "yaml: "))
		return nil
	}
	if len(doc.Content) == 0 || isNull(deref(doc.Content[0])) {
		p.r.add(0, "file is empty")
		return nil
	}
	root := deref(doc.Content[0])
	start := p.r.mark()
	f, ok := p.r.fields(root, "set", "schema", "title", "level", "section", "default_language", "questions", "groups")
	if !ok && f == nil {
		return nil
	}
	s := &Set{Questions: []Question{}, Groups: []Group{}}

	if n := f["schema"]; n == nil {
		p.r.add(root.Line, "missing required field %q", "schema")
	} else if v, ok := p.r.integer(n, "schema"); ok {
		if v != SchemaVersion {
			p.r.add(n.Line, "unsupported schema %d (supported: %d)", v, SchemaVersion)
		}
		s.Schema = v
	}
	if n := p.required(f, root, "title"); n != nil {
		s.Title, _ = p.r.text(n, "title")
	}
	if n := p.required(f, root, "level"); n != nil {
		s.Level, _ = p.level(n)
	}
	if n := f["section"]; n != nil {
		s.Section, _ = p.section(n)
	}
	if n := p.required(f, root, "default_language"); n != nil {
		s.DefaultLanguage, _ = p.language(n, "default_language")
	}
	headerFailed := p.r.failedSince(start)

	sc := scope{level: s.Level, section: s.Section}
	total := 0
	if n := f["questions"]; n != nil {
		if items, ok := p.r.seq(n, "questions"); ok {
			total += len(items)
			for _, it := range items {
				if q, ok := p.question(it, sc); ok {
					s.Questions = append(s.Questions, q)
				}
			}
		}
	}
	if n := f["groups"]; n != nil {
		if items, ok := p.r.seq(n, "groups"); ok {
			for _, it := range items {
				total++
				if g, ok := p.group(it, sc); ok {
					s.Groups = append(s.Groups, g)
				}
			}
		}
	}
	if total == 0 && !p.r.failedSince(start) {
		p.r.add(root.Line, "set contains no questions")
		return nil
	}
	if headerFailed {
		return nil
	}
	return s
}

func (p *parser) required(f map[string]*yaml.Node, parent *yaml.Node, key string) *yaml.Node {
	n := f[key]
	if n == nil {
		p.r.add(parent.Line, "missing required field %q", key)
	}
	return n
}

func (p *parser) group(n *yaml.Node, sc scope) (Group, bool) {
	start := p.r.mark()
	f, ok := p.r.fields(n, "group", "id", "section", "level", "text", "image", "audio", "tags", "questions")
	if !ok && f == nil {
		return Group{}, false
	}
	g := Group{Line: n.Line, Level: sc.level, Section: sc.section, Questions: []Question{}}
	if idn := p.required(f, n, "id"); idn != nil {
		g.ID, _ = p.id(idn)
	}
	if v := f["section"]; v != nil {
		g.Section, _ = p.section(v)
	} else if g.Section == "" {
		p.r.add(n.Line, "missing section (set it on the group or as set default)")
	}
	if v := f["level"]; v != nil {
		g.Level, _ = p.level(v)
	}
	if v := f["text"]; v != nil {
		g.Text, _ = p.r.text(v, "text")
	}
	if v := f["image"]; v != nil {
		g.Image, _ = p.image(v)
	}
	if v := f["audio"]; v != nil {
		g.Audio, _ = p.audio(v)
	}
	if v := f["tags"]; v != nil {
		g.Tags, _ = p.tags(v)
	}
	if f["text"] == nil && f["image"] == nil && f["audio"] == nil {
		p.r.add(n.Line, "group needs at least one of text, image, audio")
	}
	headerFailed := p.r.failedSince(start)

	qn := p.required(f, n, "questions")
	if qn == nil {
		return Group{}, false
	}
	items, ok := p.r.seq(qn, "questions")
	if !ok {
		return Group{}, false
	}
	if len(items) == 0 {
		p.r.add(qn.Line, "group has no questions")
		return Group{}, false
	}
	qs := scope{level: g.Level, section: g.Section, inGroup: true, groupAudio: f["audio"] != nil}
	for _, it := range items {
		if q, ok := p.question(it, qs); ok {
			g.Questions = append(g.Questions, q)
		}
	}
	if headerFailed || len(g.Questions) == 0 {
		return Group{}, false
	}
	return g, true
}

var choiceOnly = []string{"options", "answer", "shuffle"}
var orderingOnly = []string{"before", "tokens", "after", "alternatives"}

func (p *parser) question(n *yaml.Node, sc scope) (Question, bool) {
	start := p.r.mark()
	f, ok := p.r.fields(n, "question", "id", "section", "level", "format", "prompt",
		"options", "answer", "shuffle", "before", "tokens", "after", "alternatives",
		"image", "audio", "explanation", "tags", "reference")
	if !ok && f == nil {
		return Question{}, false
	}
	q := Question{Line: n.Line, Level: sc.level, Section: sc.section, Format: FormatChoice}
	if v := p.required(f, n, "id"); v != nil {
		q.ID, _ = p.id(v)
	}
	for _, key := range []string{"section", "level"} {
		if v := f[key]; v != nil && sc.inGroup {
			p.r.add(v.Line, "%s is not allowed on a question inside a group; set it on the group", key)
		}
	}
	if !sc.inGroup {
		if v := f["section"]; v != nil {
			q.Section, _ = p.section(v)
		} else if q.Section == "" {
			p.r.add(n.Line, "missing section (set it on the question or as set default)")
		}
		if v := f["level"]; v != nil {
			q.Level, _ = p.level(v)
		}
	}
	if v := f["format"]; v != nil {
		if s, ok := p.r.plain(v, "format"); ok {
			if s != FormatChoice && s != FormatOrdering {
				p.r.add(v.Line, "unknown format %q (use %s or %s)", s, FormatChoice, FormatOrdering)
			}
			q.Format = s
		}
	}
	if v := f["prompt"]; v != nil {
		q.Prompt, _ = p.r.text(v, "prompt")
	}
	if v := f["image"]; v != nil {
		q.Image, _ = p.image(v)
	}
	if v := f["audio"]; v != nil {
		q.Audio, _ = p.audio(v)
	}
	if v := f["explanation"]; v != nil {
		q.Explanation, _ = p.langMap(v, "explanation")
	}
	if v := f["tags"]; v != nil {
		q.Tags, _ = p.tags(v)
	}
	if v := f["reference"]; v != nil {
		q.Reference, _ = p.r.plain(v, "reference")
	}

	switch q.Format {
	case FormatChoice:
		p.forbid(f, orderingOnly, "only allowed with format: ordering")
		p.choice(&q, f, n, sc.groupAudio || f["audio"] != nil)
	case FormatOrdering:
		p.forbid(f, choiceOnly, "not allowed with format: ordering")
		p.ordering(&q, f, n)
	}
	if p.r.failedSince(start) {
		return Question{}, false
	}
	return q, true
}

func (p *parser) forbid(f map[string]*yaml.Node, keys []string, why string) {
	for _, k := range keys {
		if v := f[k]; v != nil {
			p.r.add(v.Line, "field %q is %s", k, why)
		}
	}
}

const (
	minOptions, maxOptions = 3, 4
	minTokens, maxTokens   = 2, 8
)

func (p *parser) choice(q *Question, f map[string]*yaml.Node, n *yaml.Node, hasAudio bool) {
	if f["prompt"] == nil && !hasAudio {
		p.r.add(n.Line, "missing required field %q", "prompt")
	}
	q.Shuffle = q.Section != SectionListening
	if v := f["shuffle"]; v != nil {
		q.Shuffle, _ = p.r.boolean(v, "shuffle")
	}
	on := p.required(f, n, "options")
	if on != nil {
		if opts, ok := p.r.texts(on, "option"); ok {
			if len(opts) < minOptions || len(opts) > maxOptions {
				p.r.add(on.Line, "needs %d or %d options, has %d", minOptions, maxOptions, len(opts))
			}
			q.Options = opts
		}
	}
	an := p.required(f, n, "answer")
	if an == nil {
		return
	}
	a, ok := p.r.integer(an, "answer")
	if !ok {
		return
	}
	switch {
	case a < 1:
		p.r.add(an.Line, "answer %d is out of range (1 = first option)", a)
	case q.Options != nil && a > len(q.Options):
		p.r.add(an.Line, "answer %d is out of range (1 to %d, 1 = first option)", a, len(q.Options))
	}
	q.Answer = a
}

func (p *parser) ordering(q *Question, f map[string]*yaml.Node, n *yaml.Node) {
	if v := f["before"]; v != nil {
		q.Before, _ = p.r.text(v, "before")
	}
	if v := f["after"]; v != nil {
		q.After, _ = p.r.text(v, "after")
	}
	tn := p.required(f, n, "tokens")
	if tn == nil {
		return
	}
	tokens, ok := p.r.texts(tn, "token")
	if !ok {
		return
	}
	if len(tokens) < minTokens || len(tokens) > maxTokens {
		p.r.add(tn.Line, "needs %d to %d tokens, has %d", minTokens, maxTokens, len(tokens))
		return
	}
	q.Tokens = tokens
	an := f["alternatives"]
	if an == nil {
		return
	}
	items, ok := p.r.seq(an, "alternatives")
	if !ok {
		return
	}
	sorted := slices.Sorted(slices.Values(tokens))
	seen := [][]string{tokens}
	for i, it := range items {
		field := "alternative " + strconv.Itoa(i+1)
		alt, ok := p.r.texts(it, field)
		if !ok {
			continue
		}
		if !slices.Equal(slices.Sorted(slices.Values(alt)), sorted) {
			p.r.add(it.Line, "%s must use exactly the same tokens as tokens, only reordered", field)
			continue
		}
		if slices.ContainsFunc(seen, func(s []string) bool { return slices.Equal(s, alt) }) {
			p.r.add(it.Line, "%s repeats tokens or an earlier alternative", field)
			continue
		}
		seen = append(seen, alt)
		q.Alternatives = append(q.Alternatives, alt)
	}
}

func (p *parser) id(n *yaml.Node) (string, bool) {
	v, ok := p.r.plain(n, "id")
	if !ok {
		return "", false
	}
	if !ValidID(v) {
		p.r.add(n.Line, "invalid id %q (3 to 64 characters A-Z a-z 0-9 -, not starting with -; generate with: jlpt newid)", v)
		return "", false
	}
	return v, true
}

func (p *parser) section(n *yaml.Node) (string, bool) {
	v, ok := p.r.plain(n, "section")
	if !ok {
		return "", false
	}
	if !contains(Sections, v) {
		p.r.add(n.Line, "unknown section %q (use one of: %s)", v, strings.Join(Sections, ", "))
		return "", false
	}
	return v, true
}

func (p *parser) level(n *yaml.Node) (string, bool) {
	v, ok := p.r.plain(n, "level")
	if !ok {
		return "", false
	}
	if !contains(Levels, v) {
		p.r.add(n.Line, "unknown level %q (use one of: %s)", v, strings.Join(Levels, ", "))
		return "", false
	}
	return v, true
}

func (p *parser) language(n *yaml.Node, field string) (string, bool) {
	v, ok := p.r.plain(n, field)
	if !ok {
		return "", false
	}
	if !ValidLanguage(v) {
		hint := ""
		if v == "jp" {
			hint = " (Japanese is ja)"
		}
		p.r.add(n.Line, "unknown language code %q in %s%s; use ISO 639-1 codes such as ja, de, en", v, field, hint)
		return "", false
	}
	return v, true
}

func (p *parser) langMap(n *yaml.Node, field string) (LangMap, bool) {
	if n.Kind != yaml.MappingNode {
		p.r.add(n.Line, "%s must map language codes to text, e.g. %s: { en: \"...\" }", field, field)
		return nil, false
	}
	if len(n.Content) == 0 {
		p.r.add(n.Line, "%s has no entries", field)
		return nil, false
	}
	ok := true
	var m LangMap
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := deref(n.Content[i]), deref(n.Content[i+1])
		lang, ok2 := p.language(k, field)
		if !ok2 {
			ok = false
			continue
		}
		if seen[lang] {
			p.r.add(k.Line, "duplicate language %q in %s", lang, field)
			ok = false
			continue
		}
		seen[lang] = true
		t, ok2 := p.r.text(v, field+"."+lang)
		if !ok2 {
			ok = false
			continue
		}
		m = append(m, LangText{Lang: lang, Text: t})
	}
	return m, ok
}

func (p *parser) tags(n *yaml.Node) ([]string, bool) {
	items, ok := p.r.seq(n, "tags")
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		v, ok2 := p.r.plain(it, "tag")
		if !ok2 {
			ok = false
			continue
		}
		out = append(out, v)
	}
	return out, ok
}

func (p *parser) image(n *yaml.Node) (*Image, bool) {
	start := p.r.mark()
	f, ok := p.r.fields(n, "image", "file", "alt")
	if !ok && f == nil {
		return nil, false
	}
	img := &Image{}
	if v := p.required(f, n, "file"); v != nil {
		img.File, _ = p.mediaFile(v, "image", ImageExtensions)
	}
	if v := f["alt"]; v != nil {
		img.Alt, _ = p.langMap(v, "alt")
	}
	return img, !p.r.failedSince(start)
}

func (p *parser) audio(n *yaml.Node) (*Audio, bool) {
	start := p.r.mark()
	f, ok := p.r.fields(n, "audio", "file", "transcript")
	if !ok && f == nil {
		return nil, false
	}
	a := &Audio{}
	if v := p.required(f, n, "file"); v != nil {
		a.File, _ = p.mediaFile(v, "audio", AudioExtensions)
	}
	if v := f["transcript"]; v != nil {
		a.Transcript, _ = p.r.text(v, "transcript")
	}
	return a, !p.r.failedSince(start)
}

func (p *parser) mediaFile(n *yaml.Node, kind string, exts []string) (string, bool) {
	v, ok := p.r.plain(n, kind+" file")
	if !ok {
		return "", false
	}
	if strings.ContainsAny(v, `/\`) {
		p.r.add(n.Line, "%s file %q: use the file name only, no folders", kind, v)
		return "", false
	}
	if !ValidMediaName(v) || !contains(exts, path.Ext(v)) {
		p.r.add(n.Line, "invalid %s file name %q (characters A-Z a-z 0-9 . _ -, extension one of: %s)",
			kind, v, strings.Join(exts, " "))
		return "", false
	}
	if p.opts.MediaExists != nil && !p.opts.MediaExists(v) {
		p.r.add(n.Line, "%s file %q not found in media/", kind, v)
		return "", false
	}
	return v, true
}
