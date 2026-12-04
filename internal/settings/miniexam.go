package settings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// Mini exam limits (SPEC section 10). Vocabulary and grammar count
// questions; reading and listening count units (group or single question).
// Keep in sync with the frontend (MINI_EXAM_LIMITS).
const (
	MiniExamQuestionsMax = 50
	MiniExamUnitsMax     = 10
	AudioPlaysMin        = 1
	AudioPlaysMax        = 9
)

// MiniExam is the composition of the last started mini exam: one count per
// section and the section order.
type MiniExam struct {
	Order      [4]string `json:"order"`
	Vocabulary int       `json:"vocabulary"`
	Grammar    int       `json:"grammar"`
	Reading    int       `json:"reading"`
	Listening  int       `json:"listening"`
}

// StandardMiniExam is the standard composition: about 15 minutes, JLPT order.
func StandardMiniExam() MiniExam {
	return MiniExam{
		Order:      [4]string{content.SectionVocabulary, content.SectionGrammar, content.SectionReading, content.SectionListening},
		Vocabulary: 8, Grammar: 8, Reading: 1, Listening: 3,
	}
}

// count returns the count field of a section.
func (m *MiniExam) count(section string) *int {
	switch section {
	case content.SectionVocabulary:
		return &m.Vocabulary
	case content.SectionGrammar:
		return &m.Grammar
	case content.SectionReading:
		return &m.Reading
	case content.SectionListening:
		return &m.Listening
	}
	return nil
}

func countMax(section string) int {
	if section == content.SectionReading || section == content.SectionListening {
		return MiniExamUnitsMax
	}
	return MiniExamQuestionsMax
}

// validOrder reports whether order names every section exactly once.
func validOrder(order []string) bool {
	if len(order) != len(content.Sections) {
		return false
	}
	for _, s := range content.Sections {
		if !slices.Contains(order, s) {
			return false
		}
	}
	return true
}

// Validate reports the first invalid field.
func (m MiniExam) Validate() error {
	if !validOrder(m.Order[:]) {
		return fmt.Errorf("mini exam order must name each section once (%s), got %v", strings.Join(content.Sections, ", "), m.Order)
	}
	total := 0
	for _, s := range content.Sections {
		n := *m.count(s)
		if n < 0 || n > countMax(s) {
			return fmt.Errorf("mini exam %s must be 0 to %d, got %d", s, countMax(s), n)
		}
		total += n
	}
	if total == 0 {
		return fmt.Errorf("mini exam needs at least one question")
	}
	return nil
}

// parseMiniExam reads the mini_exam mapping. Invalid or unknown subfields
// are problems and keep their standard value. A total of zero falls back to
// the standard counts.
func parseMiniExam(k0, v *yaml.Node, add func(line int, format string, args ...any)) MiniExam {
	m := StandardMiniExam()
	if v.Kind != yaml.MappingNode {
		add(v.Line, "mini_exam must be a mapping (key: value)")
		return m
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(v.Content); i += 2 {
		k, val := v.Content[i], v.Content[i+1]
		if seen[k.Value] {
			add(k.Line, "duplicate field %q in mini_exam", k.Value)
			continue
		}
		seen[k.Value] = true
		if k.Value == "order" {
			var order []string
			if val.Kind == yaml.SequenceNode {
				for _, item := range val.Content {
					if item.Kind == yaml.ScalarNode && item.Tag == "!!str" {
						order = append(order, item.Value)
					}
				}
			}
			if val.Kind == yaml.SequenceNode && len(order) == len(val.Content) && validOrder(order) {
				copy(m.Order[:], order)
			} else {
				add(val.Line, "mini_exam.order must list each section once: %s", strings.Join(content.Sections, ", "))
			}
			continue
		}
		field := m.count(k.Value)
		if field == nil {
			add(k.Line, "unknown field %q in mini_exam", k.Value)
			continue
		}
		n, err := strconv.Atoi(val.Value)
		if val.Kind == yaml.ScalarNode && val.Tag == "!!int" && err == nil && n >= 0 && n <= countMax(k.Value) {
			*field = n
		} else {
			add(val.Line, "mini_exam.%s must be a whole number from 0 to %d, got %q", k.Value, countMax(k.Value), val.Value)
		}
	}
	if m.Vocabulary+m.Grammar+m.Reading+m.Listening == 0 {
		add(k0.Line, "mini_exam needs at least one question; using the standard counts")
		std := StandardMiniExam()
		std.Order = m.Order
		m = std
	}
	return m
}

func encodeMiniExam(m MiniExam) string {
	return fmt.Sprintf(`mini_exam:
  order: [%s]
  vocabulary: %d
  grammar: %d
  reading: %d
  listening: %d
`, strings.Join(m.Order[:], ", "), m.Vocabulary, m.Grammar, m.Reading, m.Listening)
}
