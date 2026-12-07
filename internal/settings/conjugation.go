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

// ConjugationKind is the setup of one kind of word (verbs or adjectives).
// A disabled kind keeps its levels and forms, so switching it back on
// restores them.
type ConjugationKind struct {
	Enabled bool     `json:"enabled"`
	Levels  []string `json:"levels"`
	Forms   []string `json:"forms"`
}

// Conjugation is the setup of the last started conjugation drill. At least
// one kind is enabled; an enabled kind has a level and a form.
type Conjugation struct {
	Verbs      ConjugationKind `json:"verbs"`
	Adjectives ConjugationKind `json:"adjectives"`
	Count      int             `json:"count"`
	Feedback   string          `json:"feedback"`
}

// StandardConjugation drills N5 verbs in the N5 forms. Adjectives are off,
// with the N5 forms ready for switching on.
func StandardConjugation() Conjugation {
	return Conjugation{
		Verbs: ConjugationKind{
			Enabled: true,
			Levels:  []string{"N5"},
			Forms:   slices.Clone(content.VerbForms[:10]), // the N5 forms
		},
		Adjectives: ConjugationKind{
			Enabled: false,
			Levels:  []string{"N5"},
			Forms:   slices.Clone(content.AdjectiveForms[:10]), // the N5 forms
		},
		Count:    20,
		Feedback: "immediate",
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

// conjugationKinds describes the two kinds for validation and parsing.
var conjugationKinds = []struct {
	key   string // YAML key
	forms []string
	doc   string
	get   func(*Conjugation) *ConjugationKind
}{
	{"verbs", content.VerbForms, "docs/verb-format.md", func(c *Conjugation) *ConjugationKind { return &c.Verbs }},
	{"adjectives", content.AdjectiveForms, "docs/adjective-format.md", func(c *Conjugation) *ConjugationKind { return &c.Adjectives }},
}

// Validate reports the first invalid field.
func (c Conjugation) Validate() error {
	for _, k := range conjugationKinds {
		kind := k.get(&c)
		if !known(kind.Levels, content.Levels) {
			return fmt.Errorf("conjugation.%s.levels must name levels of %v, each once, got %v", k.key, content.Levels, kind.Levels)
		}
		if !known(kind.Forms, k.forms) {
			return fmt.Errorf("conjugation.%s.forms must name known forms, each once, got %v", k.key, kind.Forms)
		}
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

// kinds checks that a kind is enabled and every enabled kind has a level
// and a form.
func (c Conjugation) kinds() error {
	if !c.Verbs.Enabled && !c.Adjectives.Enabled {
		return fmt.Errorf("conjugation needs verbs or adjectives enabled")
	}
	for _, k := range conjugationKinds {
		kind := k.get(&c)
		if kind.Enabled && (len(kind.Levels) == 0 || len(kind.Forms) == 0) {
			return fmt.Errorf("conjugation.%s is enabled, so it needs at least one level and one form", k.key)
		}
	}
	return nil
}

// parseConjugation reads the conjugation mapping. Invalid or unknown
// subfields are problems and keep their standard value. Fields that are
// valid alone but not together (nothing enabled, an enabled kind without
// levels or forms) make the whole setup standard.
func parseConjugation(v *yaml.Node, add func(line int, format string, args ...any)) Conjugation {
	c := StandardConjugation()
	if v.Kind != yaml.MappingNode {
		add(v.Line, "conjugation must be a mapping (key: value)")
		return c
	}
	eachField(v, "conjugation", add, func(k, val *yaml.Node) {
		switch k.Value {
		case "verbs":
			parseConjugationKind(val, conjugationKinds[0].key, conjugationKinds[0].forms, conjugationKinds[0].doc, &c.Verbs, add)
		case "adjectives":
			parseConjugationKind(val, conjugationKinds[1].key, conjugationKinds[1].forms, conjugationKinds[1].doc, &c.Adjectives, add)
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
	})
	if err := c.kinds(); err != nil {
		add(v.Line, "%v; using the standard setup", err)
		return StandardConjugation()
	}
	return c
}

// parseConjugationKind reads one kind's mapping into kind, which holds the
// standard values. Invalid subfields are problems and keep them.
func parseConjugationKind(v *yaml.Node, key string, forms []string, doc string, kind *ConjugationKind, add func(line int, format string, args ...any)) {
	path := "conjugation." + key
	if v.Kind != yaml.MappingNode {
		add(v.Line, "%s must be a mapping (key: value)", path)
		return
	}
	list := func(n *yaml.Node, all []string, field, what string) ([]string, bool) {
		if l := stringList(n); l != nil && known(l, all) {
			return l, true
		}
		add(n.Line, "%s.%s must list %s, each once", path, field, what)
		return nil, false
	}
	eachField(v, path, add, func(k, val *yaml.Node) {
		switch k.Value {
		case "enabled":
			if val.Kind == yaml.ScalarNode && val.Tag == "!!bool" {
				kind.Enabled = val.Value == "true"
			} else {
				add(val.Line, "%s.enabled must be true or false, got %q", path, val.Value)
			}
		case "levels":
			if l, ok := list(val, content.Levels, "levels", fmt.Sprintf("levels (%s)", strings.Join(content.Levels, ", "))); ok {
				kind.Levels = l
			}
		case "forms":
			if l, ok := list(val, forms, "forms", "known forms ("+doc+")"); ok {
				kind.Forms = l
			}
		default:
			add(k.Line, "unknown field %q in %s", k.Value, path)
		}
	})
}

// eachField calls fn for every key and value of mapping v, reporting
// duplicate keys instead.
func eachField(v *yaml.Node, path string, add func(line int, format string, args ...any), fn func(k, val *yaml.Node)) {
	seen := map[string]bool{}
	for i := 0; i+1 < len(v.Content); i += 2 {
		k, val := v.Content[i], v.Content[i+1]
		if seen[k.Value] {
			add(k.Line, "duplicate field %q in %s", k.Value, path)
			continue
		}
		seen[k.Value] = true
		fn(k, val)
	}
}

// stringList returns nil if n is not a list of strings; an empty list is
// an empty, non-nil slice.
func stringList(n *yaml.Node) []string {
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

func encodeConjugation(c Conjugation) string {
	kind := func(name string, k ConjugationKind) string {
		return fmt.Sprintf("  %s:\n    enabled: %t\n    levels: [%s]\n    forms: [%s]\n",
			name, k.Enabled, strings.Join(k.Levels, ", "), strings.Join(k.Forms, ", "))
	}
	return "conjugation:\n" + kind("verbs", c.Verbs) + kind("adjectives", c.Adjectives) +
		fmt.Sprintf("  count: %d\n  feedback: %s\n", c.Count, c.Feedback)
}
