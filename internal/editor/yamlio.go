package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Set files are edited as yaml.Node trees: changes touch only the nodes
// they change, so comments, key order, and quoting of everything else
// survive. The whole file is then re-encoded (docs/milestones/04-admin.md, D1).

func deref(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

// parseDoc parses a set file. It returns the document node.
func parseDoc(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || deref(doc.Content[0]).Kind != yaml.MappingNode {
		return nil, errors.New("file is not a mapping")
	}
	return &doc, nil
}

// encodeDoc renders a document with 2-space indentation and restores the
// blank lines yaml.v3 drops (see addBlankLines).
func encodeDoc(doc *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode YAML: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("encode YAML: %w", err)
	}
	return addBlankLines(buf.Bytes()), nil
}

// addBlankLines puts one blank line before the top-level keys questions and
// groups and between the items of these lists (2-space "- " lines). Comment
// lines directly above such a line move with it. Nothing else changes.
func addBlankLines(data []byte) []byte {
	lines := strings.SplitAfter(string(data), "\n")
	out := make([]string, 0, len(lines)+32)
	inList := false // inside the top-level questions or groups list
	for _, line := range lines {
		listKey := strings.HasPrefix(line, "questions:") || strings.HasPrefix(line, "groups:")
		if line != "" && line[0] != ' ' && line[0] != '#' && line[0] != '\n' {
			inList = listKey
		}
		item := inList && strings.HasPrefix(line, "  - ")
		if listKey || item {
			comment := "#"
			if item {
				comment = "  #"
			}
			// Insert above the comment block that belongs to this line.
			at := len(out)
			for at > 0 && strings.HasPrefix(out[at-1], comment) {
				at--
			}
			if at > 0 && strings.TrimSpace(out[at-1]) != "" && !isListKeyLine(out[at-1]) {
				out = slices.Insert(out, at, "\n")
			}
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, ""))
}

func isListKeyLine(line string) bool {
	l := strings.TrimRight(line, "\r\n")
	return l == "questions:" || l == "groups:"
}

// nodeJSON renders a node as JSON. Mapping keys keep their order, which
// matters for language maps (display falls back to the first entry).
func nodeJSON(n *yaml.Node) json.RawMessage {
	var b bytes.Buffer
	writeJSONNode(&b, n)
	return b.Bytes()
}

func writeJSONNode(b *bytes.Buffer, n *yaml.Node) {
	n = deref(n)
	if n == nil {
		b.WriteString("null")
		return
	}
	switch n.Kind {
	case yaml.MappingNode:
		b.WriteByte('{')
		for i := 0; i+1 < len(n.Content); i += 2 {
			if i > 0 {
				b.WriteByte(',')
			}
			k, _ := json.Marshal(deref(n.Content[i]).Value)
			b.Write(k)
			b.WriteByte(':')
			writeJSONNode(b, n.Content[i+1])
		}
		b.WriteByte('}')
	case yaml.SequenceNode:
		b.WriteByte('[')
		for i, c := range n.Content {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSONNode(b, c)
		}
		b.WriteByte(']')
	case yaml.ScalarNode:
		switch n.Tag {
		case "!!null":
			b.WriteString("null")
			return
		case "!!bool":
			b.WriteString(strconv.FormatBool(n.Value == "true"))
			return
		case "!!int":
			if v, err := strconv.ParseInt(n.Value, 10, 64); err == nil {
				b.WriteString(strconv.FormatInt(v, 10))
				return
			}
		case "!!float":
			if v, err := strconv.ParseFloat(n.Value, 64); err == nil && !math.IsInf(v, 0) && !math.IsNaN(v) {
				b.WriteString(strconv.FormatFloat(v, 'g', -1, 64))
				return
			}
		}
		s, _ := json.Marshal(n.Value)
		b.Write(s)
	default:
		b.WriteString("null")
	}
}

// jsonNode parses a JSON value into a node tree with the styles used for new
// content: block mappings, double-quoted strings, literal blocks for
// multi-line text, flow style for short lists of single-line values.
func jsonNode(data []byte) (*yaml.Node, error) {
	if !json.Valid(data) {
		return nil, errors.New("invalid JSON")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return nil, errors.New("invalid JSON")
	}
	n := doc.Content[0]
	if k := duplicateKey(n); k != "" {
		return nil, fmt.Errorf("duplicate key %q", k)
	}
	normalize(n)
	return n, nil
}

// duplicateKey returns a key that appears twice in one object, or "".
func duplicateKey(n *yaml.Node) string {
	switch n.Kind {
	case yaml.MappingNode:
		seen := map[string]bool{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i].Value
			if seen[k] {
				return k
			}
			seen[k] = true
			if d := duplicateKey(n.Content[i+1]); d != "" {
				return d
			}
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if d := duplicateKey(c); d != "" {
				return d
			}
		}
	}
	return ""
}

const maxFlowWidth = 60

func normalize(n *yaml.Node) {
	n.Line, n.Column = 0, 0
	switch n.Kind {
	case yaml.MappingNode:
		n.Style = 0
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			k.Style, k.Line, k.Column = 0, 0, 0
			normalize(n.Content[i+1])
		}
	case yaml.SequenceNode:
		width := 0
		flow := len(n.Content) > 0
		for _, c := range n.Content {
			normalize(c)
			if c.Kind != yaml.ScalarNode || strings.Contains(c.Value, "\n") {
				flow = false
			}
			width += utf8.RuneCountInString(c.Value) + 4
		}
		n.Style = 0
		if flow && width <= maxFlowWidth {
			n.Style = yaml.FlowStyle
		}
	case yaml.ScalarNode:
		n.Style = scalarStyle(n)
	}
}

func scalarStyle(n *yaml.Node) yaml.Style {
	if n.Tag != "!!str" {
		return 0
	}
	if strings.Contains(n.Value, "\n") {
		return yaml.LiteralStyle
	}
	return yaml.DoubleQuotedStyle
}

// fieldOrder is where new keys go. Keys not listed (language codes) are
// appended in the order given.
var fieldOrder = []string{
	"schema", "title", "id", "level", "section", "default_language", "format",
	"text", "prompt", "before", "tokens", "after", "alternatives",
	"options", "answer", "shuffle", "file", "alt", "transcript", "image", "audio",
	"explanation", "tags", "reference", "questions", "groups",
}

func orderOf(key string) int {
	if i := slices.Index(fieldOrder, key); i >= 0 {
		return i
	}
	return len(fieldOrder)
}

// merge returns nw with as much of old as still applies: unchanged scalars
// keep their node (style, comments), mappings and lists are merged
// recursively, and comments of a replaced node move to its replacement.
func merge(old, nw *yaml.Node) *yaml.Node {
	old = deref(old)
	if old == nil {
		return nw
	}
	switch {
	case old.Kind == yaml.ScalarNode && nw.Kind == yaml.ScalarNode:
		if old.Value == nw.Value && old.Tag == nw.Tag {
			return old
		}
		keepComments(old, nw)
		// Keep the quoting style of the old value where it still fits.
		if nw.Tag == "!!str" && old.Tag == "!!str" && !strings.Contains(nw.Value, "\n") &&
			old.Style&(yaml.LiteralStyle|yaml.FoldedStyle) == 0 {
			nw.Style = old.Style
		}
		return nw
	case old.Kind == yaml.MappingNode && nw.Kind == yaml.MappingNode:
		return mergeMapping(old, nw)
	case old.Kind == yaml.SequenceNode && nw.Kind == yaml.SequenceNode:
		return mergeSequence(old, nw)
	default:
		keepComments(old, nw)
		return nw
	}
}

func keepComments(old, nw *yaml.Node) {
	nw.HeadComment, nw.LineComment, nw.FootComment = old.HeadComment, old.LineComment, old.FootComment
}

// mergeMapping keeps old keys that nw still has, in their old order, and
// drops the others. New keys are inserted by fieldOrder.
func mergeMapping(old, nw *yaml.Node) *yaml.Node {
	newVals := map[string]*yaml.Node{}
	var newKeys []*yaml.Node
	for i := 0; i+1 < len(nw.Content); i += 2 {
		k := nw.Content[i]
		newVals[k.Value] = nw.Content[i+1]
		newKeys = append(newKeys, k)
	}
	out := &yaml.Node{Kind: yaml.MappingNode, Tag: old.Tag, Style: old.Style}
	keepComments(old, out)
	have := map[string]bool{}
	for i := 0; i+1 < len(old.Content); i += 2 {
		k := deref(old.Content[i])
		v, ok := newVals[k.Value]
		if !ok {
			continue
		}
		have[k.Value] = true
		out.Content = append(out.Content, k, merge(old.Content[i+1], v))
	}
	for _, k := range newKeys {
		if have[k.Value] {
			continue
		}
		at := len(out.Content)
		if o := orderOf(k.Value); o < len(fieldOrder) {
			at = 0
			for i := 0; i+1 < len(out.Content); i += 2 {
				if orderOf(out.Content[i].Value) <= o {
					at = i + 2
				}
			}
		}
		out.Content = slices.Insert(out.Content, at, k, newVals[k.Value])
	}
	if out.Style == yaml.FlowStyle && len(out.Content) > 0 && len(old.Content) == 0 {
		out.Style = 0
	}
	return out
}

func mergeSequence(old, nw *yaml.Node) *yaml.Node {
	out := &yaml.Node{Kind: yaml.SequenceNode, Tag: old.Tag, Style: old.Style}
	keepComments(old, out)
	for i, c := range nw.Content {
		if i < len(old.Content) {
			out.Content = append(out.Content, merge(old.Content[i], c))
			continue
		}
		// An added text takes the quoting of its neighbours ([a, b] stays
		// unquoted); the encoder still quotes where YAML needs it.
		if len(old.Content) > 0 && c.Kind == yaml.ScalarNode && c.Tag == "!!str" && !strings.Contains(c.Value, "\n") {
			last := deref(old.Content[len(old.Content)-1])
			if last.Kind == yaml.ScalarNode && last.Tag == "!!str" && last.Style&(yaml.LiteralStyle|yaml.FoldedStyle) == 0 {
				c.Style = last.Style
			}
		}
		out.Content = append(out.Content, c)
	}
	if out.Style == yaml.FlowStyle {
		if len(old.Content) == 0 {
			out.Style = nw.Style // was "[]": use the style chosen for the new content
		}
		for _, c := range out.Content {
			if deref(c).Kind != yaml.ScalarNode || strings.Contains(deref(c).Value, "\n") {
				out.Style = 0
			}
		}
	}
	return out
}

// mapGet returns the value of key in mapping n, or nil.
func mapGet(n *yaml.Node, key string) *yaml.Node {
	n = deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if deref(n.Content[i]).Value == key {
			return deref(n.Content[i+1])
		}
	}
	return nil
}

// mapSet sets key in mapping n, inserting it by fieldOrder if new.
func mapSet(n *yaml.Node, key string, v *yaml.Node) {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if deref(n.Content[i]).Value == key {
			n.Content[i+1] = v
			return
		}
	}
	k := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
	at := len(n.Content)
	o := orderOf(key)
	for i := 0; i+1 < len(n.Content); i += 2 {
		if orderOf(deref(n.Content[i]).Value) > o {
			at = i
			break
		}
	}
	n.Content = slices.Insert(n.Content, at, k, v)
}

// mapDelete removes key from mapping n.
func mapDelete(n *yaml.Node, key string) {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if deref(n.Content[i]).Value == key {
			n.Content = slices.Delete(n.Content, i, i+2)
			return
		}
	}
}

func scalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func wrapDoc(n *yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{n}}
}
