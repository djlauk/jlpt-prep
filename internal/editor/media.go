package editor

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/djlauk/jlpt-prep/internal/content"
	"github.com/djlauk/jlpt-prep/internal/fsutil"
)

// Upload limits (docs/milestones/04-admin.md, D3).
const (
	MaxImageSize = 10 << 20
	MaxAudioSize = 50 << 20
)

// MediaFile is one file in media/.
type MediaFile struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // "image" or "audio"
	Size int64  `json:"size"`
	// UsedBy lists the items that reference the file. Empty: orphaned.
	UsedBy []MediaUse `json:"usedBy"`
}

// MediaUse is one reference to a media file.
type MediaUse struct {
	Set string `json:"set"`
	// ID of the question or group; empty if it has no valid ID.
	ID string `json:"id"`
}

// MediaList is returned by Media.
type MediaList struct {
	Files []MediaFile `json:"files"`
	// Unscanned lists set files that could not be read for references
	// (YAML syntax errors). While not empty, orphans cannot be deleted.
	Unscanned []string `json:"unscanned"`
}

func mediaKind(name string) string {
	ext := path.Ext(name)
	switch {
	case slices.Contains(content.ImageExtensions, ext):
		return "image"
	case slices.Contains(content.AudioExtensions, ext):
		return "audio"
	}
	return ""
}

// Media lists media files with their users.
func (e *Editor) Media() (*MediaList, error) {
	refs, unscanned, err := e.references()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(e.opts.MediaDir)
	if err != nil {
		return nil, fmt.Errorf("read media folder: %w", err)
	}
	list := &MediaList{Files: []MediaFile{}, Unscanned: unscanned}
	for _, en := range entries {
		name := en.Name()
		if !en.Type().IsRegular() || !content.ValidMediaName(name) {
			continue
		}
		info, err := en.Info()
		if err != nil {
			continue
		}
		users := refs[name]
		if users == nil {
			users = []MediaUse{}
		}
		list.Files = append(list.Files, MediaFile{Name: name, Kind: mediaKind(name), Size: info.Size(), UsedBy: users})
	}
	return list, nil
}

// references scans all set files for image and audio files, including
// items that fail validation: deleting their media would make them worse.
func (e *Editor) references() (map[string][]MediaUse, []string, error) {
	entries, err := os.ReadDir(e.opts.SetsDir)
	if err != nil {
		return nil, nil, fmt.Errorf("read sets folder: %w", err)
	}
	refs := map[string][]MediaUse{}
	unscanned := []string{}
	for _, en := range entries {
		name := en.Name()
		if !en.Type().IsRegular() || !content.IsSetFile(name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(e.opts.SetsDir, name))
		var doc *yaml.Node
		if err == nil {
			doc, err = parseDoc(data)
		}
		if err != nil {
			unscanned = append(unscanned, name)
			continue
		}
		walkMedia(doc.Content[0], "", func(file *yaml.Node, id string) {
			refs[file.Value] = append(refs[file.Value], MediaUse{Set: name, ID: id})
		})
	}
	return refs, unscanned, nil
}

// walkMedia calls fn for every image and audio file scalar below n, with the
// ID of the innermost item around it ("" outside items or without an ID).
func walkMedia(n *yaml.Node, id string, fn func(file *yaml.Node, id string)) {
	n = deref(n)
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.MappingNode:
		if v := itemID(n); v != "" {
			id = v
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := deref(n.Content[i]).Value
			if k == "image" || k == "audio" {
				if f := mapGet(n.Content[i+1], "file"); f != nil && f.Kind == yaml.ScalarNode {
					fn(f, id)
				}
			}
			walkMedia(n.Content[i+1], id, fn)
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			walkMedia(c, id, fn)
		}
	}
}

// OnConflict tells Upload what to do when the name exists with other content.
type OnConflict string

const (
	ConflictFail    OnConflict = ""        // report a MediaConflictError
	ConflictRename  OnConflict = "rename"  // save under a free name (name-2.ext)
	ConflictReplace OnConflict = "replace" // replace the existing file
)

// MediaConflictError: a different file with that name exists.
type MediaConflictError struct {
	Name string
	// Suggestion is a free name for the upload.
	Suggestion string
}

func (e *MediaConflictError) Error() string {
	return fmt.Sprintf("a different file named %q exists", e.Name)
}

// TooLargeError: the upload exceeds the limit for its kind.
type TooLargeError struct{ Limit int64 }

func (e *TooLargeError) Error() string {
	return fmt.Sprintf("file is larger than %d MiB", e.Limit>>20)
}

// UploadResult describes a stored upload.
type UploadResult struct {
	// Name is the stored file name (differs from the request after a rename).
	Name string `json:"name"`
	// Reused: a file with the same name and content existed; nothing written.
	Reused bool `json:"reused"`
}

// Upload stores a media file. The name must already be a valid media name
// (content.ValidMediaName); it is never changed silently, only with
// ConflictRename. The content must match the extension.
func (e *Editor) Upload(name string, r io.Reader, onConflict OnConflict) (*UploadResult, error) {
	if !content.ValidMediaName(name) {
		return nil, badRequest("invalid media file name %q (A-Z a-z 0-9 . _ -, no folders, extension one of: %s %s)",
			name, strings.Join(content.ImageExtensions, " "), strings.Join(content.AudioExtensions, " "))
	}
	switch onConflict {
	case ConflictFail, ConflictRename, ConflictReplace:
	default:
		return nil, badRequest("unknown conflict choice %q", onConflict)
	}
	limit := int64(MaxImageSize)
	if mediaKind(name) == "audio" {
		limit = MaxAudioSize
	}
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read upload: %w", err)
	}
	if int64(len(data)) > limit {
		return nil, &TooLargeError{Limit: limit}
	}
	if err := checkMediaContent(name, data); err != nil {
		return nil, err
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	existing, err := os.ReadFile(filepath.Join(e.opts.MediaDir, name))
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", name, err)
	case bytes.Equal(existing, data):
		return &UploadResult{Name: name, Reused: true}, nil
	case onConflict == ConflictReplace:
	case onConflict == ConflictRename:
		name = e.freeName(name, nil)
	default:
		return nil, &MediaConflictError{Name: name, Suggestion: e.freeName(name, nil)}
	}
	if err := fsutil.WriteFileAtomic(filepath.Join(e.opts.MediaDir, name), data); err != nil {
		return nil, err
	}
	e.reload()
	return &UploadResult{Name: name}, nil
}

// freeName returns name-2.ext, name-3.ext, ... whichever does not exist
// and is not taken.
func (e *Editor) freeName(name string, taken map[string]bool) string {
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d%s", base, i, ext)
		if _, err := os.Stat(filepath.Join(e.opts.MediaDir, cand)); errors.Is(err, os.ErrNotExist) && !taken[cand] {
			return cand
		}
	}
}

// DeleteMedia removes an orphaned media file.
func (e *Editor) DeleteMedia(name string) error {
	if !content.ValidMediaName(name) {
		return badRequest("invalid media file name %q", name)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	refs, unscanned, err := e.references()
	if err != nil {
		return err
	}
	if len(unscanned) > 0 {
		return &ReadOnlyError{Reason: "cannot check which files are in use: fix " + strings.Join(unscanned, ", ") + " first"}
	}
	if users := refs[name]; len(users) > 0 {
		return badRequest("%s is used by %d item(s); only unused files can be deleted", name, len(users))
	}
	p := filepath.Join(e.opts.MediaDir, name)
	info, err := os.Lstat(p)
	if errors.Is(err, os.ErrNotExist) || (err == nil && !info.Mode().IsRegular()) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	if err := os.Remove(p); err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	e.reload()
	return nil
}

// checkMediaContent checks that data is what the extension says.
func checkMediaContent(name string, data []byte) error {
	ext := path.Ext(name)
	ok := false
	switch ext {
	case ".png":
		ok = bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n"))
	case ".jpg", ".jpeg":
		ok = bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF})
	case ".webp":
		ok = len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP"
	case ".ogg":
		ok = bytes.HasPrefix(data, []byte("OggS"))
	case ".mp3":
		ok = bytes.HasPrefix(data, []byte("ID3")) || (len(data) >= 2 && data[0] == 0xFF && data[1]&0xE0 == 0xE0)
	case ".svg":
		if err := checkSVG(data); err != nil {
			return badRequest("%s: %v", name, err)
		}
		return nil
	}
	if !ok {
		return badRequest("%s: the content is not a %s file", name, strings.TrimPrefix(ext, "."))
	}
	return nil
}

// checkSVG accepts well-formed SVG without scripts. SVG is shown via <img>
// and served with a sandbox policy anyway; this keeps active content out of
// the data directory, which participants exchange.
func checkSVG(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	root := true
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("not a valid SVG file: %v", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			if root && name != "svg" {
				return errors.New("not an SVG file (root element is not <svg>)")
			}
			root = false
			if name == "script" || name == "foreignobject" {
				return fmt.Errorf("<%s> is not allowed in SVG files", t.Name.Local)
			}
			for _, a := range t.Attr {
				attr := strings.ToLower(a.Name.Local)
				val := strings.ToLower(strings.TrimSpace(a.Value))
				if strings.HasPrefix(attr, "on") {
					return fmt.Errorf("event attribute %q is not allowed in SVG files", a.Name.Local)
				}
				if attr == "href" && strings.HasPrefix(val, "javascript:") {
					return errors.New("javascript: links are not allowed in SVG files")
				}
			}
		case xml.Directive:
			if bytes.Contains(bytes.ToUpper(t), []byte("ENTITY")) {
				return errors.New("entity declarations are not allowed in SVG files")
			}
		}
	}
	if root {
		return errors.New("not an SVG file (empty)")
	}
	return nil
}
