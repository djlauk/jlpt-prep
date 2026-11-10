package content

import (
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// The set is decoded into yaml.Node trees instead of structs: nodes carry
// line numbers for every value, and walking them by hand lets one bad field
// drop only its question instead of the whole file.

func deref(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

func kindName(n *yaml.Node) string {
	switch n.Kind {
	case yaml.MappingNode:
		return "a mapping"
	case yaml.SequenceNode:
		return "a list"
	case yaml.ScalarNode:
		if n.Tag == "!!null" {
			return "empty"
		}
		return "a single value"
	}
	return "unknown"
}

// fields reads a mapping. It reports a non-mapping node, duplicate keys,
// and keys not in allowed. Values of unknown keys are not returned.
func (r *reporter) fields(n *yaml.Node, what string, allowed ...string) (map[string]*yaml.Node, bool) {
	n = deref(n)
	if n.Kind != yaml.MappingNode {
		r.add(n.Line, "%s must be a mapping (key: value), got %s", what, kindName(n))
		return nil, false
	}
	ok := true
	m := make(map[string]*yaml.Node, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := deref(n.Content[i]), deref(n.Content[i+1])
		if k.Kind != yaml.ScalarNode {
			r.add(k.Line, "%s has an invalid key", what)
			ok = false
			continue
		}
		if _, dup := m[k.Value]; dup {
			r.add(k.Line, "duplicate field %q in %s", k.Value, what)
			ok = false
			continue
		}
		if !contains(allowed, k.Value) {
			r.add(k.Line, "unknown field %q in %s", k.Value, what)
			ok = false
			continue
		}
		m[k.Value] = v
	}
	return m, ok
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}

// plain reads a scalar as a string (IDs, codes, names). Booleans and null
// are rejected so that `true` or an empty value is not taken as text.
func (r *reporter) plain(n *yaml.Node, field string) (string, bool) {
	if n.Kind != yaml.ScalarNode || isNull(n) {
		r.add(n.Line, "%s must be a text value, got %s", field, kindName(n))
		return "", false
	}
	if n.Tag == "!!bool" {
		r.add(n.Line, "%s must be a text value, got %q (quote it)", field, n.Value)
		return "", false
	}
	v := strings.TrimRight(n.Value, "\r\n")
	if strings.TrimSpace(v) == "" {
		r.add(n.Line, "%s must not be empty", field)
		return "", false
	}
	return v, true
}

// text reads a scalar that may contain furigana and checks the notation.
func (r *reporter) text(n *yaml.Node, field string) (string, bool) {
	v, ok := r.plain(n, field)
	if !ok {
		return "", false
	}
	if err := CheckFurigana(v); err != nil {
		r.add(n.Line, "%s: %v", field, err)
		return "", false
	}
	return v, true
}

func (r *reporter) integer(n *yaml.Node, field string) (int, bool) {
	if n.Kind != yaml.ScalarNode || n.Tag != "!!int" {
		r.add(n.Line, "%s must be a whole number", field)
		return 0, false
	}
	v, err := strconv.Atoi(n.Value)
	if err != nil {
		r.add(n.Line, "%s must be a whole number", field)
		return 0, false
	}
	return v, true
}

func (r *reporter) boolean(n *yaml.Node, field string) (bool, bool) {
	if n.Kind != yaml.ScalarNode || n.Tag != "!!bool" {
		r.add(n.Line, "%s must be true or false", field)
		return false, false
	}
	return n.Value == "true", true
}

func (r *reporter) seq(n *yaml.Node, field string) ([]*yaml.Node, bool) {
	if n.Kind != yaml.SequenceNode {
		r.add(n.Line, "%s must be a list, got %s", field, kindName(n))
		return nil, false
	}
	out := make([]*yaml.Node, len(n.Content))
	for i, c := range n.Content {
		out[i] = deref(c)
	}
	return out, true
}

// texts reads a list of unique furigana texts.
func (r *reporter) texts(n *yaml.Node, field string) ([]string, bool) {
	items, ok := r.seq(n, field)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for i, it := range items {
		v, ok2 := r.text(it, field+" "+strconv.Itoa(i+1))
		if !ok2 {
			ok = false
			continue
		}
		if seen[v] {
			r.add(it.Line, "%s: %q appears twice", field, v)
			ok = false
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out, ok
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
