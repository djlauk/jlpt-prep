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

// Conjugation is the setup of the last started conjugation drill. Verbs
// and adjectives each have levels and forms; empty forms leave that kind
// out, but not both kinds.
type Conjugation struct {
	Levels          []string `json:"levels"` // verb levels
	Forms           []string `json:"forms"`  // verb forms
	AdjectiveLevels []string `json:"adjectiveLevels"`
	AdjectiveForms  []string `json:"adjectiveForms"`
	Count           int      `json:"count"`
	Feedback        string   `json:"feedback"`
}

// StandardConjugation drills N5 verbs in the N5 forms; adjectives are off.
func StandardConjugation() Conjugation {
	return Conjugation{
		Levels:          []string{"N5"},
		Forms:           slices.Clone(content.VerbForms[:10]), // the N5 forms
		AdjectiveLevels: []string{"N5"},
		AdjectiveForms:  []string{},
		Count:           20,
		Feedback:        "immediate",
	}
}

// known reports whether list has no duplicates and uses only values from
// all. It may be empty.
func known(list, all []string) bool {
	for i, v := range list {
		if !slices.Contains(all, v) || slices.Contains(list[:i], v) {
			return false
		}
	}
	return true
}

// Validate reports the first invalid field.
func (c Conjugation) Validate() error {
	if !known(c.Levels, content.Levels) || !known(c.AdjectiveLevels, content.Levels) {
		return fmt.Errorf("conjugation levels must name levels of %v, each once, got %v and %v", content.Levels, c.Levels, c.AdjectiveLevels)
	}
	if !known(c.Forms, content.VerbForms) {
		return fmt.Errorf("conjugation forms must name known verb forms, each once, got %v", c.Forms)
	}
	if !known(c.AdjectiveForms, content.AdjectiveForms) {
		return fmt.Errorf("conjugation adjective forms must name known adjective forms, each once, got %v", c.AdjectiveForms)
	}
	if err := c.kinds(); err != nil {
		return err
	}
	if c.Count < 1 || c.Count > ConjugationCountMax {
		return fmt.Errorf("conjugation count must be 1 to %d, got %d", ConjugationCountMax, c.Count)
	}
	if c.Feedback != "immediate" && c.Feedback != "end" {
		return fmt.Errorf("conjugation feedback must be immediate or end, got %q", c.Feedback)
	}
	return nil
}

// kinds checks that verbs or adjectives are drilled, each with a level.
func (c Conjugation) kinds() error {
	switch {
	case len(c.Forms) == 0 && len(c.AdjectiveForms) == 0:
		return fmt.Errorf("conjugation needs verb forms or adjective forms")
	case len(c.Forms) > 0 && len(c.Levels) == 0:
		return fmt.Errorf("conjugation.levels must name at least one level when verb forms are set")
	case len(c.AdjectiveForms) > 0 && len(c.AdjectiveLevels) == 0:
		return fmt.Errorf("conjugation.adjective_levels must name at least one level when adjective forms are set")
	}
	return nil
}

// parseConjugation reads the conjugation mapping. Invalid or unknown
// subfields are problems and keep their standard value. Fields that are
// valid alone but not together (no forms at all, forms without levels)
// make the whole setup standard.
func parseConjugation(v *yaml.Node, add func(line int, format string, args ...any)) Conjugation {
	c := StandardConjugation()
	if v.Kind != yaml.MappingNode {
		add(v.Line, "conjugation must be a mapping (key: value)")
		return c
	}
	// strings_ returns nil if n is not a list of strings; an empty list is
	// an empty, non-nil slice.
	strings_ := func(n *yaml.Node) []string {
		if n.Kind != yaml.SequenceNode {
			return nil
		}
		out := []string{}
		for _, it := range n.Content {
			if it.Kind != yaml.ScalarNode || it.Tag != "!!str" {
				return nil
			}
			out = append(out, it.Value)
		}
		return out
	}
	list := func(n *yaml.Node, all []string, field, what string) ([]string, bool) {
		if l := strings_(n); l != nil && known(l, all) {
			return l, true
		}
		add(n.Line, "conjugation.%s must list %s, each once", field, what)
		return nil, false
	}
	levels := fmt.Sprintf("levels (%s)", strings.Join(content.Levels, ", "))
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
			if l, ok := list(val, content.Levels, "levels", levels); ok {
				c.Levels = l
			}
		case "forms":
			if l, ok := list(val, content.VerbForms, "forms", "known verb forms (docs/verb-format.md)"); ok {
				c.Forms = l
			}
		case "adjective_levels":
			if l, ok := list(val, content.Levels, "adjective_levels", levels); ok {
				c.AdjectiveLevels = l
			}
		case "adjective_forms":
			if l, ok := list(val, content.AdjectiveForms, "adjective_forms", "known adjective forms (docs/adjective-format.md)"); ok {
				c.AdjectiveForms = l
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
	if err := c.kinds(); err != nil {
		add(v.Line, "%v; using the standard setup", err)
		return StandardConjugation()
	}
	return c
}

func encodeConjugation(c Conjugation) string {
	return fmt.Sprintf(`conjugation:
  levels: [%s]
  forms: [%s]
  adjective_levels: [%s]
  adjective_forms: [%s]
  count: %d
  feedback: %s
`, strings.Join(c.Levels, ", "), strings.Join(c.Forms, ", "),
		strings.Join(c.AdjectiveLevels, ", "), strings.Join(c.AdjectiveForms, ", "), c.Count, c.Feedback)
}
