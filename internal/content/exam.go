package content

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Exam is one loaded full exam structure (docs/exam-format.md). ID is the
// file name.
type Exam struct {
	ID         string      `json:"id"`
	Schema     int         `json:"schema"`
	Title      LangMap     `json:"title"`
	Level      string      `json:"level"`
	AudioPlays int         `json:"audioPlays"`
	Parts      []ExamPart  `json:"parts"`
	Scoring    ExamScoring `json:"scoring"`
}

// ExamPart is one timed part (a JLPT test section).
type ExamPart struct {
	ID        string         `json:"id"`
	Title     LangMap        `json:"title"`
	Minutes   int            `json:"minutes"`
	Questions []SectionCount `json:"questions"` // in file order
}

// SectionCount is a number of questions from one section.
type SectionCount struct {
	Section string `json:"section"`
	Count   int    `json:"count"`
}

// ExamScoring says how the result is scored.
type ExamScoring struct {
	PassTotal int              `json:"passTotal"`
	Sections  []ScoringSection `json:"sections"`
}

// ScoringSection scores several sections together.
type ScoringSection struct {
	ID       string   `json:"id"`
	Title    LangMap  `json:"title"`
	Sections []string `json:"sections"`
	Max      int      `json:"max"`
	Pass     int      `json:"pass"`
}

// ExamProblemPrefix marks exam problems among set problems in the UI.
const ExamProblemPrefix = "exams/"

// Exams is the result of loading all exam files.
type Exams struct {
	Exams    []*Exam   `json:"exams"`
	Problems []Problem `json:"problems"` // File is "exams/<name>"
	LoadedAt time.Time `json:"loadedAt"`
}

// LoadExams reads all exam files from dir in name order. It never fails:
// unreadable directories and files become problems. Files are only read.
func LoadExams(dir string) *Exams {
	out := &Exams{Exams: []*Exam{}, Problems: []Problem{}, LoadedAt: time.Now()}
	entries, err := os.ReadDir(dir)
	if err != nil {
		out.Problems = append(out.Problems, Problem{File: ExamProblemPrefix, Message: "cannot read exams folder: " + err.Error()})
		return out
	}
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !IsSetFile(name) {
			continue
		}
		data, err := readLimited(filepath.Join(dir, name))
		if err != nil {
			out.Problems = append(out.Problems, Problem{File: ExamProblemPrefix + name, Message: err.Error()})
			continue
		}
		exam, problems := ParseExam(name, data)
		for _, pr := range problems {
			pr.File = ExamProblemPrefix + pr.File
			out.Problems = append(out.Problems, pr)
		}
		if exam != nil {
			out.Exams = append(out.Exams, exam)
		}
	}
	return out
}

// ExamStore holds the current exams and reloads them on request. Safe for
// concurrent use.
type ExamStore struct {
	dir   string
	mu    sync.RWMutex
	exams *Exams
}

// NewExamStore loads the exams from dir.
func NewExamStore(dir string) *ExamStore {
	s := &ExamStore{dir: dir}
	s.Reload()
	return s
}

// Exams returns the current exams. Callers must not modify them.
func (s *ExamStore) Exams() *Exams {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.exams
}

// Reload reads all exam files again.
func (s *ExamStore) Reload() *Exams {
	exams := LoadExams(s.dir)
	s.mu.Lock()
	s.exams = exams
	s.mu.Unlock()
	return exams
}

// Exam file limits.
const (
	DefaultAudioPlays = 1
	maxAudioPlays     = 9
	maxMinutes        = 300
	maxSectionCount   = 200
	maxScoringPoints  = 1000
)

var examPartID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// ParseExam parses and validates one exam file. Any problem skips the whole
// file: the exam is nil then.
func ParseExam(file string, data []byte) (*Exam, []Problem) {
	p := &parser{r: reporter{file: file}}
	e := p.exam(data)
	if len(p.r.problems) > 0 {
		return nil, p.r.problems
	}
	e.ID = file
	return e, nil
}

func (p *parser) exam(data []byte) *Exam {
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
	f, ok := p.r.fields(root, "exam", "schema", "title", "level", "audio_plays", "parts", "scoring")
	if !ok && f == nil {
		return nil
	}
	e := &Exam{AudioPlays: DefaultAudioPlays, Parts: []ExamPart{}}

	if n := p.required(f, root, "schema"); n != nil {
		if v, ok := p.r.integer(n, "schema"); ok {
			if v != SchemaVersion {
				p.r.add(n.Line, "unsupported schema %d (supported: %d)", v, SchemaVersion)
			}
			e.Schema = v
		}
	}
	if n := p.required(f, root, "title"); n != nil {
		e.Title, _ = p.langMap(n, "title")
	}
	if n := p.required(f, root, "level"); n != nil {
		e.Level, _ = p.level(n)
	}
	if n := f["audio_plays"]; n != nil {
		e.AudioPlays, _ = p.intRange(n, "audio_plays", 1, maxAudioPlays)
	}

	partOf := map[string]string{} // section -> part ID
	if n := p.required(f, root, "parts"); n != nil {
		if items, ok := p.r.seq(n, "parts"); ok {
			if len(items) == 0 {
				p.r.add(n.Line, "parts is empty; an exam needs at least one part")
			}
			ids := map[string]bool{}
			for _, it := range items {
				if part, ok := p.examPart(it, ids, partOf); ok {
					e.Parts = append(e.Parts, part)
				}
			}
		}
	}
	if n := p.required(f, root, "scoring"); n != nil {
		e.Scoring = p.scoring(n, partOf)
	}
	return e
}

// syntaxError reports a YAML syntax error with its line, if known.
func (p *parser) syntaxError(err error) {
	msg, line := err.Error(), 0
	if m := yamlLine.FindStringSubmatch(msg); m != nil {
		line, _ = strconv.Atoi(m[1])
		msg = msg[len(m[0]):]
	}
	p.r.add(line, "YAML syntax error: %s", strings.TrimPrefix(msg, "yaml: "))
}

func (p *parser) intRange(n *yaml.Node, field string, lo, hi int) (int, bool) {
	v, ok := p.r.integer(n, field)
	if !ok {
		return 0, false
	}
	if v < lo || v > hi {
		p.r.add(n.Line, "%s must be %d to %d, got %d", field, lo, hi, v)
		return 0, false
	}
	return v, true
}

func (p *parser) partID(n *yaml.Node, what string, seen map[string]bool) string {
	v, ok := p.r.plain(n, what+" id")
	if !ok {
		return ""
	}
	if !examPartID.MatchString(v) {
		p.r.add(n.Line, "%s id %q: use a-z, 0-9, and -", what, v)
		return ""
	}
	if seen[v] {
		p.r.add(n.Line, "duplicate %s id %q", what, v)
		return ""
	}
	seen[v] = true
	return v
}

func (p *parser) examPart(n *yaml.Node, ids map[string]bool, partOf map[string]string) (ExamPart, bool) {
	start := p.r.mark()
	f, ok := p.r.fields(n, "part", "id", "title", "minutes", "questions")
	if !ok && f == nil {
		return ExamPart{}, false
	}
	part := ExamPart{Questions: []SectionCount{}}
	if v := p.required(f, n, "id"); v != nil {
		part.ID = p.partID(v, "part", ids)
	}
	if v := p.required(f, n, "title"); v != nil {
		part.Title, _ = p.langMap(v, "title")
	}
	if v := p.required(f, n, "minutes"); v != nil {
		part.Minutes, _ = p.intRange(v, "minutes", 1, maxMinutes)
	}
	if qn := p.required(f, n, "questions"); qn != nil {
		qn = deref(qn)
		if qn.Kind != yaml.MappingNode {
			p.r.add(qn.Line, "questions must map sections to counts, e.g. questions: { grammar: 20 }")
		} else if len(qn.Content) == 0 {
			p.r.add(qn.Line, "questions is empty; a part needs at least one section")
		}
		for i := 0; qn.Kind == yaml.MappingNode && i+1 < len(qn.Content); i += 2 {
			k, v := deref(qn.Content[i]), deref(qn.Content[i+1])
			section, ok := p.section(k)
			if !ok {
				continue
			}
			if other, dup := partOf[section]; dup {
				p.r.add(k.Line, "section %q is already used in part %q", section, other)
				continue
			}
			partOf[section] = part.ID
			if count, ok := p.intRange(v, "questions."+section, 1, maxSectionCount); ok {
				part.Questions = append(part.Questions, SectionCount{Section: section, Count: count})
			}
		}
	}
	return part, !p.r.failedSince(start)
}

func (p *parser) scoring(n *yaml.Node, partOf map[string]string) ExamScoring {
	sc := ExamScoring{Sections: []ScoringSection{}}
	f, ok := p.r.fields(n, "scoring", "pass_total", "sections")
	if !ok && f == nil {
		return sc
	}
	scoredBy := map[string]string{} // section -> scoring section ID
	total := 0
	if sn := p.required(f, n, "sections"); sn != nil {
		if items, ok := p.r.seq(sn, "scoring sections"); ok {
			if len(items) == 0 {
				p.r.add(sn.Line, "scoring sections is empty")
			}
			ids := map[string]bool{}
			for _, it := range items {
				s := p.scoringSection(it, ids, scoredBy, partOf)
				total += s.Max
				sc.Sections = append(sc.Sections, s)
			}
		}
	}
	if v := p.required(f, n, "pass_total"); v != nil {
		if pt, ok := p.r.integer(v, "pass_total"); ok {
			if pt < 0 || pt > total {
				p.r.add(v.Line, "pass_total must be 0 to %d (the sum of all max), got %d", total, pt)
			}
			sc.PassTotal = pt
		}
	}
	for _, section := range Sections {
		if part, used := partOf[section]; used && scoredBy[section] == "" {
			p.r.add(n.Line, "section %q (part %q) is in no scoring section", section, part)
		}
	}
	return sc
}

func (p *parser) scoringSection(n *yaml.Node, ids map[string]bool, scoredBy, partOf map[string]string) ScoringSection {
	s := ScoringSection{Sections: []string{}}
	f, ok := p.r.fields(n, "scoring section", "id", "title", "sections", "max", "pass")
	if !ok && f == nil {
		return s
	}
	if v := p.required(f, n, "id"); v != nil {
		s.ID = p.partID(v, "scoring section", ids)
	}
	if v := p.required(f, n, "title"); v != nil {
		s.Title, _ = p.langMap(v, "title")
	}
	if v := p.required(f, n, "sections"); v != nil {
		if items, ok := p.r.seq(v, "sections"); ok {
			if len(items) == 0 {
				p.r.add(v.Line, "sections is empty")
			}
			for _, it := range items {
				section, ok := p.section(it)
				if !ok {
					continue
				}
				if other, dup := scoredBy[section]; dup {
					p.r.add(it.Line, "section %q is already scored in %q", section, other)
					continue
				}
				if _, used := partOf[section]; !used {
					p.r.add(it.Line, "section %q is in no part", section)
					continue
				}
				scoredBy[section] = cmp.Or(s.ID, "?") // "?": the id itself is broken and reported
				s.Sections = append(s.Sections, section)
			}
		}
	}
	if v := p.required(f, n, "max"); v != nil {
		s.Max, _ = p.intRange(v, "max", 1, maxScoringPoints)
	}
	if v := p.required(f, n, "pass"); v != nil {
		if pass, ok := p.r.integer(v, "pass"); ok {
			if pass < 0 || (s.Max > 0 && pass > s.Max) {
				p.r.add(v.Line, "pass must be 0 to max (%d), got %d", s.Max, pass)
			}
			s.Pass = pass
		}
	}
	return s
}
