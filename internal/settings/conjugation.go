package settings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// ConjugationCountMax is the most items of one conjugation drill. Keep in
// sync with the frontend (CONJUGATION_COUNT_MAX).
const ConjugationCountMax = 50

// Conjugation is the setup of the last started conjugation drill.
type Conjugation struct {
	Levels   []string `json:"levels"` // verb levels
	Forms    []string `json:"forms"`
	Count    int      `json:"count"`
	Feedback string   `json:"feedback"`
}

// StandardConjugation drills N5 verbs in the N5 forms.
func StandardConjugation() Conjugation {
	return Conjugation{
		Levels:   []string{"N5"},
		Forms:    slices.Clone(content.VerbForms[:10]), // the N5 forms
		Count:    20,
		Feedback: "immediate",
	}
}

// subset reports whether list is non-empty, has no duplicates, and uses
// only values from all.
func subset(list, all []string) bool {
	if len(list) == 0 {
		return false
	}
	for i, v := range list {
		if !slices.Contains(all, v) || slices.Contains(list[:i], v) {
			return false
		}
	}
	return true
}

// Validate reports the first invalid field.
func (c Conjugation) Validate() error {
	if !subset(c.Levels, content.Levels) {
		return fmt.Errorf("conjugation levels must name at least one of %v, each once, got %v", content.Levels, c.Levels)
	}
	if !subset(c.Forms, content.VerbForms) {
		return fmt.Errorf("conjugation forms must name at least one known form, each once, got %v", c.Forms)
	}
	if c.Count < 1 || c.Count > ConjugationCountMax {
		return fmt.Errorf("conjugation count must be 1 to %d, got %d", ConjugationCountMax, c.Count)
	}
	if c.Feedback != "immediate" && c.Feedback != "end" {
		return fmt.Errorf("conjugation feedback must be immediate or end, got %q", c.Feedback)
	}
	return nil
}

// parseConjugation reads the conjugation mapping. Invalid or unknown
// subfields are problems and keep their standard value.
func parseConjugation(v *yaml.Node, add func(line int, format string, args ...any)) Conjugation {
	c := StandardConjugation()
	if v.Kind != yaml.MappingNode {
		add(v.Line, "conjugation must be a mapping (key: value)")
		return c
	}
	strings_ := func(n *yaml.Node) []string {
		if n.Kind != yaml.SequenceNode {
			return nil
		}
		var out []string
		for _, it := range n.Content {
			if it.Kind != yaml.ScalarNode || it.Tag != "!!str" {
				return nil
			}
			out = append(out, it.Value)
		}
		return out
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(v.Content); i += 2 {
		k, val := v.Content[i], v.Content[i+1]
		if seen[k.Value] {
			add(k.Line, "duplicate field %q in conjugation", k.Value)
			continue
		}
		seen[k.Value] = true
		switch k.Value {
		case "levels":
			if l := strings_(val); subset(l, content.Levels) {
				c.Levels = l
			} else {
				add(val.Line, "conjugation.levels must list levels (%s), each once", strings.Join(content.Levels, ", "))
			}
		case "forms":
			if f := strings_(val); subset(f, content.VerbForms) {
				c.Forms = f
			} else {
				add(val.Line, "conjugation.forms must list known forms (docs/verb-format.md), each once")
			}
		case "count":
			n, err := strconv.Atoi(val.Value)
			if val.Kind == yaml.ScalarNode && val.Tag == "!!int" && err == nil && n >= 1 && n <= ConjugationCountMax {
				c.Count = n
			} else {
				add(val.Line, "conjugation.count must be a whole number from 1 to %d, got %q", ConjugationCountMax, val.Value)
			}
		case "feedback":
			if val.Kind == yaml.ScalarNode && (val.Value == "immediate" || val.Value == "end") {
				c.Feedback = val.Value
			} else {
				add(val.Line, "conjugation.feedback must be immediate or end, got %q", val.Value)
			}
		default:
			add(k.Line, "unknown field %q in conjugation", k.Value)
		}
	}
	return c
}

func encodeConjugation(c Conjugation) string {
	return fmt.Sprintf(`conjugation:
  levels: [%s]
  forms: [%s]
  count: %d
  feedback: %s
`, strings.Join(c.Levels, ", "), strings.Join(c.Forms, ", "), c.Count, c.Feedback)
}
