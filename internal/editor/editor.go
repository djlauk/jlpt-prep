// Package editor changes set files and media for the admin UI. Every write
// is validated with the same parser as loading (content.ParseSet), written
// atomically, and followed by a library reload.
package editor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/djlauk/jlpt-prep/internal/content"
	"github.com/djlauk/jlpt-prep/internal/fsutil"
)

// Errors. The server maps them to HTTP status codes.
var (
	ErrNotFound = errors.New("not found")
	ErrExists   = errors.New("already exists")
	// ErrConflict: the file changed since the client read it.
	ErrConflict = errors.New("the file was changed in the meantime; reload and try again")
)

// BadRequestError is a request the editor cannot apply as given.
type BadRequestError struct{ Msg string }

func (e *BadRequestError) Error() string { return e.Msg }

func badRequest(format string, args ...any) error {
	return &BadRequestError{Msg: fmt.Sprintf(format, args...)}
}

// ReadOnlyError: the file cannot be edited in the app (for example a YAML
// syntax error). It must be fixed by hand.
type ReadOnlyError struct{ Reason string }

func (e *ReadOnlyError) Error() string { return "file can only be fixed by hand: " + e.Reason }

// ValidationError: the change would add problems. Nothing was written.
type ValidationError struct{ Problems []content.Problem }

func (e *ValidationError) Error() string {
	msgs := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		msgs[i] = p.Message
	}
	return "invalid: " + strings.Join(msgs, "; ")
}

// Options configure an Editor.
type Options struct {
	SetsDir, MediaDir, BackupsDir string
	// Store is reloaded after every write. nil skips the reload.
	Store *content.Store
	// Now is the clock for backup names. nil uses time.Now.
	Now func() time.Time
}

// Editor serializes all writes to sets and media.
type Editor struct {
	opts Options
	mu   sync.Mutex
	// imports holds staged imports by token (guarded by mu).
	imports map[string]*staged
}

// New returns an Editor.
func New(opts Options) *Editor {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &Editor{opts: opts, imports: map[string]*staged{}}
}

// RawSet is one set file as written, without defaults applied, for editing.
type RawSet struct {
	ID string `json:"id"`
	// Revision identifies the file content. Writes must send it back.
	Revision string `json:"revision"`
	// Editable is false when the file cannot be parsed into a mapping.
	Editable       bool   `json:"editable"`
	ReadOnlyReason string `json:"readOnlyReason,omitempty"`
	// Header holds all top-level fields except questions and groups.
	Header    json.RawMessage `json:"header"`
	Questions []RawItem       `json:"questions"`
	Groups    []RawGroup      `json:"groups"`
	// Problems lists all problems of the file; items repeat their own.
	Problems []content.Problem `json:"problems"`
}

// RawItem is one question (or a group without its questions).
type RawItem struct {
	// ID is empty when missing or invalid.
	ID   string          `json:"id"`
	Line int             `json:"line"`
	Data json.RawMessage `json:"data"`
	// Editable is false without a usable ID (missing, invalid, or used
	// twice in the file).
	Editable bool              `json:"editable"`
	Problems []content.Problem `json:"problems"`
}

// RawGroup is a group with its questions.
type RawGroup struct {
	RawItem
	Questions []RawItem `json:"questions"`
}

const maxSetNameLen = 200

// ValidSetName reports whether name is a plain set file name the loader
// reads: no folders, no "..", no characters Windows forbids in file names.
// It is also the guard against path traversal.
func ValidSetName(name string) bool {
	if len(name) > maxSetNameLen || !content.IsSetFile(name) || strings.Contains(name, "..") ||
		strings.ContainsAny(name, `/\:*?"<>|`) || strings.TrimSpace(name) != name {
		return false
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func revision(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

func (e *Editor) setPath(name string) (string, error) {
	if !ValidSetName(name) {
		return "", badRequest("invalid set file name %q (A-Z a-z 0-9 . _ -, ending in .yaml or .yml)", name)
	}
	return filepath.Join(e.opts.SetsDir, name), nil
}

func (e *Editor) read(name string) ([]byte, error) {
	p, err := e.setPath(name)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return nil, ErrNotFound
	}
	if info.Size() > content.MaxSetFileSize {
		return nil, &ReadOnlyError{Reason: "file is too large"}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return data, nil
}

func (e *Editor) parseOptions() content.ParseOptions {
	entries, err := os.ReadDir(e.opts.MediaDir)
	media := map[string]bool{}
	if err == nil {
		for _, en := range entries {
			if en.Type().IsRegular() {
				media[en.Name()] = true
			}
		}
	}
	return content.ParseOptions{MediaExists: func(n string) bool { return media[n] }}
}

func (e *Editor) problems(name string, data []byte) []content.Problem {
	return problemsWith(name, data, e.parseOptions())
}

func problemsWith(name string, data []byte, opts content.ParseOptions) []content.Problem {
	_, p := content.ParseSet(name, data, opts)
	if p == nil {
		p = []content.Problem{}
	}
	return p
}

// Set returns one set file for editing.
func (e *Editor) Set(name string) (*RawSet, error) {
	data, err := e.read(name)
	if err != nil {
		return nil, err
	}
	return e.describe(name, data), nil
}

func (e *Editor) describe(name string, data []byte) *RawSet {
	rs := &RawSet{ID: name, Revision: revision(data), Header: json.RawMessage("{}"),
		Questions: []RawItem{}, Groups: []RawGroup{}, Problems: e.problems(name, data)}
	doc, err := parseDoc(data)
	if err != nil {
		rs.ReadOnlyReason = err.Error()
		return rs
	}
	rs.Editable = true
	root := doc.Content[0]
	header := &yaml.Node{Kind: yaml.MappingNode}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if k := deref(root.Content[i]).Value; k != "questions" && k != "groups" {
			header.Content = append(header.Content, root.Content[i], root.Content[i+1])
		}
	}
	rs.Header = nodeJSON(header)

	counts := idCounts(root)
	item := func(n *yaml.Node, skipKey string) RawItem {
		n = deref(n)
		data := n
		if skipKey != "" && n.Kind == yaml.MappingNode {
			data = &yaml.Node{Kind: yaml.MappingNode}
			for i := 0; i+1 < len(n.Content); i += 2 {
				if deref(n.Content[i]).Value != skipKey {
					data.Content = append(data.Content, n.Content[i], n.Content[i+1])
				}
			}
		}
		id := itemID(n)
		return RawItem{ID: id, Line: n.Line, Data: nodeJSON(data), Editable: id != "" && counts[id] == 1, Problems: []content.Problem{}}
	}
	for _, q := range seqItems(mapGet(root, "questions")) {
		rs.Questions = append(rs.Questions, item(q, ""))
	}
	for _, g := range seqItems(mapGet(root, "groups")) {
		rg := RawGroup{RawItem: item(g, "questions"), Questions: []RawItem{}}
		for _, q := range seqItems(mapGet(g, "questions")) {
			rg.Questions = append(rg.Questions, item(q, ""))
		}
		rs.Groups = append(rs.Groups, rg)
	}
	assignProblems(rs, root)
	return rs
}

// assignProblems gives every problem to the item whose lines contain it.
func assignProblems(rs *RawSet, root *yaml.Node) {
	type anchor struct {
		line int
		dst  *[]content.Problem
	}
	var anchors []anchor
	for i := range rs.Questions {
		anchors = append(anchors, anchor{rs.Questions[i].Line, &rs.Questions[i].Problems})
	}
	for i := range rs.Groups {
		g := &rs.Groups[i]
		anchors = append(anchors, anchor{g.Line, &g.Problems})
		for j := range g.Questions {
			anchors = append(anchors, anchor{g.Questions[j].Line, &g.Questions[j].Problems})
		}
	}
	for _, k := range []string{"questions", "groups"} {
		if l := keyLine(root, k); l > 0 {
			anchors = append(anchors, anchor{l, nil})
		}
	}
	slices.SortStableFunc(anchors, func(a, b anchor) int { return a.line - b.line })
	for _, p := range rs.Problems {
		var dst *[]content.Problem
		for _, a := range anchors {
			if a.line > p.Line {
				break
			}
			dst = a.dst
		}
		if dst != nil && p.Line > 0 {
			*dst = append(*dst, p)
		}
	}
}

func keyLine(m *yaml.Node, key string) int {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if deref(m.Content[i]).Value == key {
			return m.Content[i].Line
		}
	}
	return 0
}

func seqItems(n *yaml.Node) []*yaml.Node {
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	out := make([]*yaml.Node, len(n.Content))
	for i, c := range n.Content {
		out[i] = deref(c)
	}
	return out
}

func itemID(n *yaml.Node) string {
	v := mapGet(n, "id")
	if v == nil || v.Kind != yaml.ScalarNode || !content.ValidID(v.Value) {
		return ""
	}
	return v.Value
}

// idCounts counts item IDs in the file (questions, groups, group questions).
func idCounts(root *yaml.Node) map[string]int {
	c := map[string]int{}
	for _, q := range seqItems(mapGet(root, "questions")) {
		c[itemID(q)]++
	}
	for _, g := range seqItems(mapGet(root, "groups")) {
		c[itemID(g)]++
		for _, q := range seqItems(mapGet(g, "questions")) {
			c[itemID(q)]++
		}
	}
	return c
}

// focusHeader marks a change of the set header in validate.
const focusHeader = "#header"

// change applies fn to the file's root mapping, validates, and writes.
// fn returns the focus: the ID of the changed item (whose problems must all
// be gone), focusHeader, or "" (only no new problems).
func (e *Editor) change(name, rev string, fn func(root *yaml.Node) (string, error)) (*RawSet, string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	data, err := e.read(name)
	if err != nil {
		return nil, "", err
	}
	if rev != revision(data) {
		return nil, "", ErrConflict
	}
	doc, err := parseDoc(data)
	if err != nil {
		return nil, "", &ReadOnlyError{Reason: err.Error()}
	}
	focus, err := fn(doc.Content[0])
	if err != nil {
		return nil, "", err
	}
	out, err := encodeDoc(doc)
	if err != nil {
		return nil, "", err
	}
	if err := e.validate(name, data, out, focus); err != nil {
		return nil, "", err
	}
	if err := e.write(name, out); err != nil {
		return nil, "", err
	}
	return e.describe(name, out), focus, nil
}

func (e *Editor) write(name string, data []byte) error {
	p, err := e.setPath(name)
	if err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomic(p, data); err != nil {
		return err
	}
	e.reload()
	return nil
}

func (e *Editor) reload() {
	if e.opts.Store != nil {
		e.opts.Store.Reload()
	}
}

// validate rejects a change that adds problems to the file, or leaves any
// problem in the focused item. Problems the file already had elsewhere do
// not block. Problems are compared by message: line numbers shift.
func (e *Editor) validate(name string, before, after []byte, focus string) error {
	return validateWith(e.parseOptions(), name, before, after, focus)
}

func validateWith(opts content.ParseOptions, name string, before, after []byte, focus string) error {
	oldP, newP := problemsWith(name, before, opts), problemsWith(name, after, opts)
	seen := map[string]int{}
	for _, p := range oldP {
		seen[p.Message]++
	}
	var bad []content.Problem
	from, to := focusRange(after, focus)
	for _, p := range newP {
		// A new set has no questions yet; editing its header must still work.
		inFocus := p.Line >= from && p.Line < to && p.Message != msgNoQuestions
		if seen[p.Message] > 0 && !inFocus {
			seen[p.Message]--
			continue
		}
		bad = append(bad, p)
	}
	if len(bad) > 0 {
		return &ValidationError{Problems: bad}
	}
	return nil
}

// focusRange returns the lines [from, to) of the focused part of the file.
// An item ends where the next item (or nested question) starts.
func focusRange(data []byte, focus string) (int, int) {
	if focus == "" {
		return 0, 0
	}
	doc, err := parseDoc(data)
	if err != nil {
		return 0, 0
	}
	root := doc.Content[0]
	const eof = int(^uint(0) >> 1)
	var starts []int
	for _, k := range []string{"questions", "groups"} {
		if l := keyLine(root, k); l > 0 {
			starts = append(starts, l)
		}
	}
	from := 0
	if focus == focusHeader {
		from = 1
	}
	visit := func(n *yaml.Node) {
		starts = append(starts, n.Line)
		if itemID(n) == focus {
			from = n.Line
		}
	}
	for _, q := range seqItems(mapGet(root, "questions")) {
		visit(q)
	}
	for _, g := range seqItems(mapGet(root, "groups")) {
		visit(g)
		for _, q := range seqItems(mapGet(g, "questions")) {
			visit(q)
		}
	}
	if from == 0 {
		return 0, 0
	}
	to := eof
	for _, s := range starts {
		if s > from && s < to {
			to = s
		}
	}
	return from, to
}

// Header fields that can be edited. schema stays as it is.
var headerFields = []string{"title", "level", "section", "default_language"}

// objectNode parses a JSON object body and checks its keys.
func objectNode(body []byte, allowed []string, what string) (*yaml.Node, error) {
	n, err := jsonNode(body)
	if err != nil {
		return nil, badRequest("%s: %v", what, err)
	}
	if n.Kind != yaml.MappingNode {
		return nil, badRequest("%s must be a JSON object", what)
	}
	if allowed != nil {
		for i := 0; i+1 < len(n.Content); i += 2 {
			if k := n.Content[i].Value; !slices.Contains(allowed, k) {
				return nil, badRequest("%s: field %q cannot be set here", what, k)
			}
		}
	}
	return n, nil
}

// CreateSet creates a new set file with the given header and no questions
// yet. The file then shows "set contains no questions" until one is added.
func (e *Editor) CreateSet(name string, header []byte) (*RawSet, error) {
	p, err := e.setPath(name)
	if err != nil {
		return nil, err
	}
	h, err := objectNode(header, headerFields, "set")
	if err != nil {
		return nil, err
	}
	root := &yaml.Node{Kind: yaml.MappingNode}
	root.Content = append(root.Content, scalar("schema"), &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: fmt.Sprint(content.SchemaVersion)})
	for i := 0; i+1 < len(h.Content); i += 2 {
		mapSet(root, h.Content[i].Value, h.Content[i+1])
	}
	mapSet(root, "questions", &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle})
	out, err := encodeDoc(wrapDoc(root))
	if err != nil {
		return nil, err
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if _, err := os.Stat(p); err == nil {
		return nil, ErrExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("create %s: %w", name, err)
	}
	var bad []content.Problem
	for _, pr := range e.problems(name, out) {
		if pr.Message != msgNoQuestions {
			bad = append(bad, pr)
		}
	}
	if len(bad) > 0 {
		return nil, &ValidationError{Problems: bad}
	}
	if err := e.write(name, out); err != nil {
		return nil, err
	}
	return e.describe(name, out), nil
}

// UpdateHeader replaces the editable header fields. Fields missing from
// header are removed (then validation reports required ones).
func (e *Editor) UpdateHeader(name, rev string, header []byte) (*RawSet, error) {
	h, err := objectNode(header, headerFields, "set")
	if err != nil {
		return nil, err
	}
	rs, _, err := e.change(name, rev, func(root *yaml.Node) (string, error) {
		for _, k := range headerFields {
			if v := mapGet(h, k); v != nil {
				mapSet(root, k, merge(mapGet(root, k), v))
			} else {
				mapDelete(root, k)
			}
		}
		return focusHeader, nil
	})
	return rs, err
}

// DeleteSet moves the set file to the backups folder. It returns the
// backup file name.
func (e *Editor) DeleteSet(name, rev string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	data, err := e.read(name)
	if err != nil {
		return "", err
	}
	if rev != revision(data) {
		return "", ErrConflict
	}
	if err := os.MkdirAll(e.opts.BackupsDir, 0o755); err != nil {
		return "", fmt.Errorf("backups folder: %w", err)
	}
	backup := e.opts.Now().UTC().Format("20060102-150405") + "-deleted-" + name
	if err := os.Rename(filepath.Join(e.opts.SetsDir, name), filepath.Join(e.opts.BackupsDir, backup)); err != nil {
		return "", fmt.Errorf("move %s to backups: %w", name, err)
	}
	e.reload()
	return backup, nil
}

var itemFields = []string{"section", "level", "format", "prompt", "options", "answer", "shuffle",
	"before", "tokens", "after", "alternatives", "image", "audio", "explanation", "tags", "reference",
	"text", "questions"}

// newItem builds an item node with a fresh ID in front of body's fields.
func newItem(body *yaml.Node) (*yaml.Node, string, error) {
	id, err := content.NewID()
	if err != nil {
		return nil, "", err
	}
	n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	n.Content = append(n.Content, scalar("id"), scalar(id))
	n.Content = append(n.Content, body.Content...)
	return n, id, nil
}

// list returns the list under key in mapping m, creating it if missing.
func list(m *yaml.Node, key string) (*yaml.Node, error) {
	seq := mapGet(m, key)
	if seq == nil {
		seq = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		mapSet(m, key, seq)
	}
	if seq.Kind != yaml.SequenceNode {
		return nil, badRequest("%s is not a list in the file; fix it by hand", key)
	}
	seq.Style = 0 // items are mappings: block style
	return seq, nil
}

// AddQuestion appends a single question (groupID "") or a question to a
// group. body holds the question fields without id. It returns the new ID.
func (e *Editor) AddQuestion(name, rev, groupID string, body []byte) (*RawSet, string, error) {
	q, err := objectNode(body, itemFields, "question")
	if err != nil {
		return nil, "", err
	}
	if mapGet(q, "questions") != nil || mapGet(q, "text") != nil {
		return nil, "", badRequest("question: fields \"questions\" and \"text\" belong to groups")
	}
	return e.change(name, rev, func(root *yaml.Node) (string, error) {
		parent := root
		if groupID != "" {
			loc, err := locate(root, groupID)
			if err != nil {
				return "", err
			}
			if !loc.group {
				return "", badRequest("%s is a question, not a group", groupID)
			}
			parent = loc.item
		}
		seq, err := list(parent, "questions")
		if err != nil {
			return "", err
		}
		n, id, err := newItem(q)
		if err != nil {
			return "", err
		}
		seq.Content = append(seq.Content, n)
		return id, nil
	})
}

// AddGroup appends a group. body holds the group fields with its questions,
// all without ids. It returns the new group ID.
func (e *Editor) AddGroup(name, rev string, body []byte) (*RawSet, string, error) {
	g, err := objectNode(body, itemFields, "group")
	if err != nil {
		return nil, "", err
	}
	qs := mapGet(g, "questions")
	if qs == nil || qs.Kind != yaml.SequenceNode || len(qs.Content) == 0 {
		return nil, "", badRequest("group needs at least one question")
	}
	qs.Style = 0
	for i, q := range qs.Content {
		if q.Kind != yaml.MappingNode {
			return nil, "", badRequest("group question %d must be a JSON object", i+1)
		}
		if mapGet(q, "id") != nil {
			return nil, "", badRequest("ids are assigned by the app; remove \"id\"")
		}
		if qs.Content[i], _, err = newItem(q); err != nil {
			return nil, "", err
		}
	}
	return e.change(name, rev, func(root *yaml.Node) (string, error) {
		seq, err := list(root, "groups")
		if err != nil {
			return "", err
		}
		n, id, err := newItem(g)
		if err != nil {
			return "", err
		}
		seq.Content = append(seq.Content, n)
		return id, nil
	})
}

type location struct {
	parent *yaml.Node // the list holding the item
	index  int
	item   *yaml.Node
	group  bool
}

// locate finds an item by ID. IDs used more than once in the file cannot
// be addressed.
func locate(root *yaml.Node, id string) (location, error) {
	var found []location
	scan := func(seq *yaml.Node, group bool) {
		for i, n := range seqItems(seq) {
			if itemID(n) == id {
				found = append(found, location{parent: seq, index: i, item: n, group: group})
			}
		}
	}
	scan(mapGet(root, "questions"), false)
	groups := mapGet(root, "groups")
	scan(groups, true)
	for _, g := range seqItems(groups) {
		scan(mapGet(g, "questions"), false)
	}
	switch len(found) {
	case 0:
		return location{}, ErrNotFound
	case 1:
		if found[0].item.Kind != yaml.MappingNode {
			return location{}, &ReadOnlyError{Reason: "item is not a mapping"}
		}
		return found[0], nil
	default:
		return location{}, &ReadOnlyError{Reason: fmt.Sprintf("id %q is used %d times in this file", id, len(found))}
	}
}

// UpdateItem replaces the fields of a question or group. For a group, body
// holds the group fields only; its questions stay as they are. Fields
// missing from body are removed.
func (e *Editor) UpdateItem(name, rev, id string, body []byte) (*RawSet, error) {
	b, err := objectNode(body, append([]string{"id"}, itemFields...), "item")
	if err != nil {
		return nil, err
	}
	if v := mapGet(b, "id"); v != nil {
		if v.Value != id {
			return nil, badRequest("ids never change (got %q for %q)", v.Value, id)
		}
		mapDelete(b, "id")
	}
	if mapGet(b, "questions") != nil {
		return nil, badRequest("questions of a group are changed one by one")
	}
	rs, _, err := e.change(name, rev, func(root *yaml.Node) (string, error) {
		loc, err := locate(root, id)
		if err != nil {
			return "", err
		}
		nw := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		nw.Content = append(nw.Content, scalar("id"), scalar(id))
		nw.Content = append(nw.Content, b.Content...)
		var questions *yaml.Node
		if loc.group {
			questions = mapGet(loc.item, "questions")
			if questions != nil {
				nw.Content = append(nw.Content, scalar("questions"), questions)
			}
		}
		merged := mergeMapping(loc.item, nw)
		if questions != nil {
			mapSet(merged, "questions", questions) // untouched, not rebuilt
		}
		loc.parent.Content[loc.index] = merged
		return id, nil
	})
	return rs, err
}

// DeleteItem removes a question or a whole group.
func (e *Editor) DeleteItem(name, rev, id string) (*RawSet, error) {
	rs, _, err := e.change(name, rev, func(root *yaml.Node) (string, error) {
		loc, err := locate(root, id)
		if err != nil {
			return "", err
		}
		if !loc.group && len(loc.parent.Content) == 1 && loc.parent != mapGet(root, "questions") {
			return "", badRequest("this is the last question of its group; delete the group instead")
		}
		loc.parent.Content = slices.Delete(loc.parent.Content, loc.index, loc.index+1)
		return "", nil
	})
	return rs, err
}

// msgNoQuestions is the parser's message for a set without questions.
const msgNoQuestions = "set contains no questions"
