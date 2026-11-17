package editor

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/djlauk/jlpt-prep/internal/content"
	"github.com/djlauk/jlpt-prep/internal/fsutil"
)

// Import: an uploaded file is checked against the local sets (preview),
// staged in memory under a token, and written only when the user confirms
// (apply). Items are matched by ID. Updated items are replaced where they
// live; new items go into the set file of the same name, which is created
// from the incoming file if missing (docs/milestones/04-admin.md, D4).

const (
	importTTL = 30 * time.Minute
	// maxStaged limits staged imports held in memory.
	maxStaged = 3
)

// ErrStale: sets or media changed between preview and apply.
var ErrStale = errors.New("your sets or media changed since the check; check the import again")

// Item statuses.
const (
	StatusNew       = "new"
	StatusUpdated   = "updated"
	StatusUnchanged = "unchanged"
	StatusSkipped   = "skipped"
)

// Media statuses (besides new and unchanged).
const (
	MediaConflict = "conflict" // a different file with that name exists
	MediaUnused   = "unused"   // no imported item uses it; left out
)

// MediaChoice resolves a media conflict.
type MediaChoice string

const (
	// ChoiceKeepBoth saves the incoming file under a free name and points
	// the imported items to it.
	ChoiceKeepBoth MediaChoice = "keep-both"
	ChoiceReplace  MediaChoice = "replace"
	// ChoiceSkip keeps the local file; imported items use it.
	ChoiceSkip MediaChoice = "skip"
)

// ImportItem is one top-level question or group of the import.
type ImportItem struct {
	// ID is empty when missing or invalid.
	ID        string `json:"id"`
	Kind      string `json:"kind"` // "question" or "group"
	Questions int    `json:"questions"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	Status    string `json:"status"`
	// Target is the local set file the item goes to (not for skipped).
	Target string `json:"target,omitempty"`
}

// ImportMedia is one media file of the import.
type ImportMedia struct {
	Name   string `json:"name"`
	Size   int    `json:"size"`
	Status string `json:"status"`
	// Suggestion is the name used for ChoiceKeepBoth (conflicts only).
	Suggestion string `json:"suggestion,omitempty"`
}

// ImportCounts counts questions (a group counts its questions).
type ImportCounts struct {
	New       int `json:"new"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Skipped   int `json:"skipped"`
}

// ImportPreview is the result of checking an import.
type ImportPreview struct {
	Token   string        `json:"token"`
	Expires time.Time     `json:"expires"`
	Items   []ImportItem  `json:"items"`
	Media   []ImportMedia `json:"media"`
	// MissingMedia: referenced, but neither in the import nor in media/.
	MissingMedia []string `json:"missingMedia"`
	// Problems of the import: file, line, reason. Affected items are skipped.
	Problems []content.Problem `json:"problems"`
	// Blocked lists problems the import would cause in local set files.
	// While not empty, nothing can be imported.
	Blocked []content.Problem `json:"blocked"`
	Counts  ImportCounts      `json:"counts"`
}

// ImportResult describes an applied import.
type ImportResult struct {
	Files  []string     `json:"files"` // set files written
	Media  []string     `json:"media"` // media files written
	Counts ImportCounts `json:"counts"`
}

type staged struct {
	in          *incoming
	fingerprint string
	expires     time.Time
}

// PreviewImport checks an import file (ZIP or single set file) and stages
// it. Nothing is written.
func (e *Editor) PreviewImport(name string, data []byte) (*ImportPreview, error) {
	in, err := readImport(name, data)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	local, err := e.scanLocal()
	if err != nil {
		return nil, err
	}
	pl, err := e.plan(in, local, nil, false)
	if err != nil {
		return nil, err
	}
	token, err := newToken()
	if err != nil {
		return nil, err
	}
	now := e.opts.Now()
	e.purgeImports(now)
	for len(e.imports) >= maxStaged {
		oldest := ""
		for t, s := range e.imports {
			if oldest == "" || s.expires.Before(e.imports[oldest].expires) {
				oldest = t
			}
		}
		delete(e.imports, oldest)
	}
	exp := now.Add(importTTL)
	e.imports[token] = &staged{in: in, fingerprint: local.fingerprint, expires: exp}
	pl.preview.Token = token
	pl.preview.Expires = exp.UTC()
	return &pl.preview, nil
}

// ApplyImport writes a staged import. validOnly must be true when the
// import has skipped items. Every media conflict needs a choice.
func (e *Editor) ApplyImport(token string, validOnly bool, choices map[string]MediaChoice) (*ImportResult, error) {
	for n, c := range choices {
		switch c {
		case ChoiceKeepBoth, ChoiceReplace, ChoiceSkip:
		default:
			return nil, badRequest("unknown choice %q for %s", c, n)
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.purgeImports(e.opts.Now())
	st := e.imports[token]
	if st == nil {
		return nil, ErrNotFound
	}
	local, err := e.scanLocal()
	if err != nil {
		return nil, err
	}
	if local.fingerprint != st.fingerprint {
		delete(e.imports, token)
		return nil, ErrStale
	}
	pl, err := e.plan(st.in, local, choices, true)
	if err != nil {
		return nil, err
	}
	if len(pl.preview.Blocked) > 0 {
		return nil, &ValidationError{Problems: pl.preview.Blocked}
	}
	if pl.preview.Counts.Skipped > 0 && !validOnly {
		return nil, badRequest("the import has problems; confirm importing only the valid questions")
	}

	res := &ImportResult{Files: sortedKeys(pl.writes), Media: sortedKeys(pl.media), Counts: pl.preview.Counts}
	written := false
	defer func() {
		if written {
			e.reload()
		}
	}()
	if len(res.Media) > 0 {
		if err := os.MkdirAll(e.opts.MediaDir, 0o755); err != nil {
			return nil, fmt.Errorf("media folder: %w", err)
		}
	}
	for _, n := range res.Media {
		if err := fsutil.WriteFileAtomic(filepath.Join(e.opts.MediaDir, n), pl.media[n]); err != nil {
			return nil, err
		}
		written = true
	}
	for _, n := range res.Files {
		if err := fsutil.WriteFileAtomic(filepath.Join(e.opts.SetsDir, n), pl.writes[n]); err != nil {
			return nil, err
		}
		written = true
	}
	delete(e.imports, token)
	return res, nil
}

// DiscardImport drops a staged import.
func (e *Editor) DiscardImport(token string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.imports, token)
}

func (e *Editor) purgeImports(now time.Time) {
	for t, s := range e.imports {
		if !s.expires.After(now) {
			delete(e.imports, t)
		}
	}
}

func newToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("import token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Local item kinds.
const (
	kindQuestion      = "question"
	kindGroup         = "group"
	kindGroupQuestion = "group question"
)

type localItem struct {
	file  string
	kind  string
	group string // group ID, for group questions
	node  *yaml.Node
}

type localFile struct {
	data []byte
	set  *content.Set // nil: the header is invalid
}

type localState struct {
	files map[string]*localFile
	ids   map[string][]localItem
	media map[string]bool
	// fingerprint changes when any set or media file changes.
	fingerprint string
}

// scanLocal reads all local set files and lists media. A set file with a
// YAML syntax error blocks the import: its IDs are unknown.
func (e *Editor) scanLocal() (*localState, error) {
	st := &localState{files: map[string]*localFile{}, ids: map[string][]localItem{}, media: map[string]bool{}}
	h := sha256.New()
	if entries, err := os.ReadDir(e.opts.MediaDir); err == nil {
		for _, en := range entries {
			info, err := en.Info()
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			st.media[en.Name()] = true
			fmt.Fprintf(h, "m %q %d %d\n", en.Name(), info.Size(), info.ModTime().UnixNano())
		}
	}
	entries, err := os.ReadDir(e.opts.SetsDir)
	if err != nil {
		return nil, fmt.Errorf("read sets folder: %w", err)
	}
	opts := content.ParseOptions{MediaExists: func(n string) bool { return st.media[n] }}
	for _, en := range entries {
		name := en.Name()
		if !en.Type().IsRegular() || !content.IsSetFile(name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(e.opts.SetsDir, name))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		if len(data) > content.MaxSetFileSize {
			return nil, &ReadOnlyError{Reason: fmt.Sprintf("%s is too large; fix it before importing", name)}
		}
		doc, err := parseDoc(data)
		if err != nil {
			return nil, &ReadOnlyError{Reason: fmt.Sprintf("%s has a YAML syntax error; fix it before importing", name)}
		}
		fmt.Fprintf(h, "s %q %s\n", name, revision(data))
		set, _ := content.ParseSet(name, data, opts)
		st.files[name] = &localFile{data: data, set: set}
		root := doc.Content[0]
		add := func(n *yaml.Node, kind, group string) {
			if id := itemID(n); id != "" {
				st.ids[id] = append(st.ids[id], localItem{file: name, kind: kind, group: group, node: n})
			}
		}
		for _, q := range seqItems(mapGet(root, "questions")) {
			add(q, kindQuestion, "")
		}
		for _, g := range seqItems(mapGet(root, "groups")) {
			add(g, kindGroup, "")
			for _, q := range seqItems(mapGet(g, "questions")) {
				add(q, kindGroupQuestion, itemID(g))
			}
		}
	}
	st.fingerprint = hex.EncodeToString(h.Sum(nil))
	return st, nil
}

// candidate is an incoming item that passed validation.
type candidate struct {
	idx    int // in preview.Items
	file   string
	node   *yaml.Node
	group  bool
	ids    []string // item ID, then the IDs of a group's questions
	set    *content.Set
	local  *localItem // nil: new
	target string
	ok     bool
	// changed: level, section, or media names were filled in or rewritten.
	changed bool
}

type importPlan struct {
	preview ImportPreview
	writes  map[string][]byte // set file → new content
	media   map[string][]byte // media file → content
}

// plan works out what an import does. With applying, every media conflict
// needs a choice in choices.
func (e *Editor) plan(in *incoming, local *localState, choices map[string]MediaChoice, applying bool) (*importPlan, error) {
	pl := &importPlan{writes: map[string][]byte{}, media: map[string][]byte{}}
	p := &pl.preview
	p.Items, p.Media, p.MissingMedia, p.Blocked = []ImportItem{}, []ImportMedia{}, []string{}, []content.Problem{}
	p.Problems = append([]content.Problem{}, in.problems...)
	problem := func(file string, line int, format string, args ...any) {
		p.Problems = append(p.Problems, content.Problem{File: file, Line: line, Message: fmt.Sprintf(format, args...)})
	}
	inOpts := content.ParseOptions{MediaExists: func(n string) bool {
		_, ok := in.media[n]
		return ok || local.media[n]
	}}

	// 1. Parse the incoming files; keep items without problems.
	docs := map[string]*yaml.Node{}
	referenced := map[string]bool{}
	firstUse := map[string]string{}
	var cands []*candidate
	for _, name := range sortedKeys(in.sets) {
		set, probs := content.ParseSet(name, in.sets[name], inOpts)
		p.Problems = append(p.Problems, probs...)
		doc, err := parseDoc(in.sets[name])
		if err != nil {
			continue // reported by ParseSet
		}
		docs[name] = doc
		root := doc.Content[0]
		walkMedia(root, "", func(f *yaml.Node, _ string) { referenced[f.Value] = true })
		validQ, validG := map[string]bool{}, map[string]int{}
		if set != nil {
			for _, q := range set.Questions {
				validQ[q.ID] = true
			}
			for _, g := range set.Groups {
				validG[g.ID] = len(g.Questions)
			}
		}
		add := func(n *yaml.Node, group bool) {
			id := itemID(n)
			it := ImportItem{ID: id, Kind: kindQuestion, Questions: 1, File: name, Line: n.Line, Status: StatusSkipped}
			ids := []string{id}
			ok := id != "" && validQ[id]
			if group {
				qs := seqItems(mapGet(n, "questions"))
				it.Kind, it.Questions = kindGroup, len(qs)
				for _, q := range qs {
					ids = append(ids, itemID(q))
				}
				ok = id != "" && validG[id] > 0
				if ok && validG[id] != len(qs) {
					ok = false
					problem(name, n.Line, "group %q skipped: all of its questions must be valid", id)
				}
			}
			if ok && hasAlias(n) {
				ok = false
				problem(name, n.Line, "%q skipped: YAML aliases (*name) can't be imported; write the values out", id)
			}
			if ok {
				for _, x := range ids {
					if where, dup := firstUse[x]; dup {
						ok = false
						problem(name, n.Line, "duplicate id %q in the import (first used in %s); skipped", x, where)
						break
					}
				}
			}
			p.Items = append(p.Items, it)
			if !ok {
				return
			}
			for _, x := range ids {
				firstUse[x] = fmt.Sprintf("%s line %d", name, n.Line)
			}
			cands = append(cands, &candidate{idx: len(p.Items) - 1, file: name, node: n, group: group, ids: ids, set: set})
		}
		for _, q := range seqItems(mapGet(root, "questions")) {
			add(q, false)
		}
		for _, g := range seqItems(mapGet(root, "groups")) {
			add(g, true)
		}
	}

	// 2. Match by ID and find the target file.
	for _, c := range cands {
		c.ok = e.match(c, local, problem)
	}

	// 3. Media used by the items that get imported.
	used := map[string]bool{}
	for _, c := range cands {
		if c.ok {
			walkMedia(c.node, "", func(f *yaml.Node, _ string) { used[f.Value] = true })
		}
	}
	for _, n := range sortedKeys(referenced) {
		if _, ok := in.media[n]; !ok && !local.media[n] && content.ValidMediaName(n) {
			p.MissingMedia = append(p.MissingMedia, n)
		}
	}
	taken := map[string]bool{}
	for n := range in.media {
		taken[n] = true
	}
	renames := map[string]string{}
	for _, n := range sortedKeys(in.media) {
		data := in.media[n]
		m := ImportMedia{Name: n, Size: len(data)}
		if !used[n] {
			m.Status = MediaUnused
			p.Media = append(p.Media, m)
			continue
		}
		existing, err := os.ReadFile(filepath.Join(e.opts.MediaDir, n))
		switch {
		case errors.Is(err, os.ErrNotExist):
			m.Status = StatusNew
			pl.media[n] = data
		case err != nil:
			return nil, fmt.Errorf("read %s: %w", n, err)
		case bytes.Equal(existing, data):
			m.Status = StatusUnchanged
		default:
			m.Status = MediaConflict
			m.Suggestion = e.freeName(n, taken)
			taken[m.Suggestion] = true
			switch choices[n] {
			case ChoiceKeepBoth:
				renames[n] = m.Suggestion
				pl.media[m.Suggestion] = data
			case ChoiceReplace:
				pl.media[n] = data
			case ChoiceSkip:
			default:
				if applying {
					return nil, badRequest("choose what to do with %s: keep both, replace, or skip", n)
				}
			}
		}
		p.Media = append(p.Media, m)
	}

	// 4. Point items to renamed media, then compare with the local items.
	for _, c := range cands {
		if !c.ok {
			continue
		}
		walkMedia(c.node, "", func(f *yaml.Node, _ string) {
			if nn, ok := renames[f.Value]; ok {
				f.Value = nn
				c.changed = true
			}
		})
		it := &p.Items[c.idx]
		it.Target = c.target
		switch {
		case c.local == nil:
			it.Status = StatusNew
		case bytes.Equal(nodeJSON(c.node), nodeJSON(c.local.node)):
			it.Status = StatusUnchanged
		default:
			it.Status = StatusUpdated
		}
	}
	for _, it := range p.Items {
		switch it.Status {
		case StatusNew:
			p.Counts.New += it.Questions
		case StatusUpdated:
			p.Counts.Updated += it.Questions
		case StatusUnchanged:
			p.Counts.Unchanged += it.Questions
		default:
			p.Counts.Skipped += it.Questions
		}
	}

	// 5. Build the changed set files and check them like any edit.
	mediaOpts := content.ParseOptions{MediaExists: func(n string) bool {
		_, ok := pl.media[n]
		return ok || local.media[n]
	}}
	byTarget := map[string][]*candidate{}
	for _, c := range cands {
		if s := p.Items[c.idx].Status; c.ok && (s == StatusNew || s == StatusUpdated) {
			byTarget[c.target] = append(byTarget[c.target], c)
		}
	}
	for _, target := range sortedKeys(byTarget) {
		cs := byTarget[target]
		if lf := local.files[target]; lf != nil {
			out, err := intoLocal(lf.data, cs)
			if err != nil {
				p.Blocked = append(p.Blocked, content.Problem{File: target, Message: err.Error()})
				continue
			}
			var invalid *ValidationError
			if err := validateWith(mediaOpts, target, lf.data, out, ""); errors.As(err, &invalid) {
				p.Blocked = append(p.Blocked, invalid.Problems...)
				continue
			}
			pl.writes[target] = out
			continue
		}
		out, err := newFileFrom(in.sets[target], docs[target], cs)
		if err != nil {
			return nil, err
		}
		if probs := problemsWith(target, out, mediaOpts); len(probs) > 0 {
			p.Blocked = append(p.Blocked, probs...)
			continue
		}
		pl.writes[target] = out
	}
	return pl, nil
}

// match finds where an incoming item goes. It reports why it can't be
// imported and returns false then.
func (e *Editor) match(c *candidate, local *localState, problem func(string, int, string, ...any)) bool {
	id := c.ids[0]
	skip := func(format string, args ...any) bool {
		problem(c.file, c.node.Line, format+"; skipped", args...)
		return false
	}
	kind := kindQuestion
	if c.group {
		kind = kindGroup
	}
	switch locs := local.ids[id]; len(locs) {
	case 0:
		c.target = c.file
	case 1:
		if locs[0].kind != kind {
			return skip("%q is a %s in %s and can't become a %s", id, locs[0].kind, locs[0].file, kind)
		}
		c.local = &locs[0]
		c.target = locs[0].file
	default:
		return skip("id %q is used more than once in your sets; fix that first", id)
	}
	for _, x := range c.ids[1:] {
		locs := local.ids[x]
		if len(locs) == 0 {
			continue
		}
		if c.local != nil && len(locs) == 1 && locs[0].kind == kindGroupQuestion && locs[0].group == id && locs[0].file == c.local.file {
			continue
		}
		return skip("question %q of group %q exists in %s outside this group", x, id, locs[0].file)
	}
	lf := local.files[c.target]
	if lf == nil {
		// On Windows "Sets.yaml" and "sets.yaml" are one file.
		if _, err := os.Stat(filepath.Join(e.opts.SetsDir, c.target)); err == nil {
			return skip("a set file named like %s exists with other upper and lower case", c.target)
		}
		return true // new file from the incoming one
	}
	if lf.set == nil {
		return skip("%s has problems in its header (title, level, ...); fix them first", c.target)
	}
	// Keep the item's level and section when the target file's defaults
	// differ from the incoming file's.
	if mapGet(c.node, "level") == nil && c.set.Level != lf.set.Level {
		mapSet(c.node, "level", scalar(c.set.Level))
	}
	if mapGet(c.node, "section") == nil && c.set.Section != "" && c.set.Section != lf.set.Section {
		mapSet(c.node, "section", scalar(c.set.Section))
	}
	return true
}

// intoLocal replaces updated items where they are and appends new ones.
func intoLocal(data []byte, cs []*candidate) ([]byte, error) {
	doc, err := parseDoc(data)
	if err != nil {
		return nil, err
	}
	root := doc.Content[0]
	for _, c := range cs {
		if c.local != nil {
			loc, err := locate(root, c.ids[0])
			if err != nil {
				return nil, err
			}
			loc.parent.Content[loc.index] = c.node
			continue
		}
		key := "questions"
		if c.group {
			key = "groups"
		}
		seq, err := list(root, key)
		if err != nil {
			return nil, err
		}
		seq.Content = append(seq.Content, c.node)
	}
	return encodeDoc(doc)
}

// newFileFrom builds a new set file from an incoming one, with only the
// given items. If those are all its items and none was changed, the file is
// taken over byte for byte.
func newFileFrom(data []byte, doc *yaml.Node, cs []*candidate) ([]byte, error) {
	root := doc.Content[0]
	keep := map[*yaml.Node]bool{}
	all := true
	for _, c := range cs {
		keep[c.node] = true
		all = all && !c.changed
	}
	for _, k := range []string{"questions", "groups"} {
		for _, n := range seqItems(mapGet(root, k)) {
			all = all && keep[n]
		}
	}
	if all {
		return data, nil
	}
	for _, k := range []string{"questions", "groups"} {
		seq := mapGet(root, k)
		if seq == nil || seq.Kind != yaml.SequenceNode {
			continue
		}
		seq.Content = slices.DeleteFunc(seq.Content, func(n *yaml.Node) bool { return !keep[deref(n)] })
		if len(seq.Content) == 0 {
			mapDelete(root, k)
		}
	}
	return encodeDoc(doc)
}

func hasAlias(n *yaml.Node) bool {
	if n.Kind == yaml.AliasNode {
		return true
	}
	for _, c := range n.Content {
		if hasAlias(c) {
			return true
		}
	}
	return false
}
