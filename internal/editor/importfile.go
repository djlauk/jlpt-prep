package editor

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// Import limits (docs/milestones/04-admin.md, D3).
const (
	// MaxImportSize limits the upload and, separately, all unpacked entries
	// together.
	MaxImportSize    = 500 << 20
	MaxImportEntries = 10000
)

// incoming is the content of an import file.
type incoming struct {
	sets  map[string][]byte // set file name → bytes
	media map[string][]byte // media file name → bytes (content checked)
	// problems lists entries that were left out.
	problems []content.Problem
}

func isZIP(data []byte) bool {
	return bytes.HasPrefix(data, []byte("PK\x03\x04")) || bytes.HasPrefix(data, []byte("PK\x05\x06"))
}

// readImport reads a ZIP file or a single set file. name is the uploaded
// file name; it names a single set file.
func readImport(name string, data []byte) (*incoming, error) {
	if isZIP(data) {
		return readZIP(data)
	}
	name = name[strings.LastIndexAny(name, `/\`)+1:]
	if !ValidSetName(name) {
		return nil, badRequest("%q is neither a ZIP file nor a set file (.yaml, .yml)", name)
	}
	if len(data) > content.MaxSetFileSize {
		return nil, &TooLargeError{Limit: content.MaxSetFileSize}
	}
	return &incoming{sets: map[string][]byte{name: data}, media: map[string][]byte{}}, nil
}

// unsafeEntry says why a ZIP entry name could point outside its folder, or
// returns "".
func unsafeEntry(name string) string {
	switch {
	case name == "":
		return "empty name"
	case strings.Contains(name, `\`):
		return `"\" in the path`
	case strings.HasPrefix(name, "/"):
		return "absolute path"
	case strings.Contains(name, ":"):
		return "drive letter or \":\" in the path"
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return "control character in the path"
		}
	}
	for _, seg := range strings.Split(strings.TrimSuffix(name, "/"), "/") {
		if seg == ".." || seg == "." || seg == "" {
			return `".", "..", or an empty folder name in the path`
		}
	}
	return ""
}

// readZIP reads sets/<file> and media/<file> entries. An unsafe entry name
// rejects the whole file: such archives are made on purpose. Other entries
// that don't fit are left out and listed as problems.
func readZIP(data []byte) (*incoming, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, badRequest("not a valid ZIP file: %v", err)
	}
	if len(zr.File) > MaxImportEntries {
		return nil, badRequest("the ZIP file has more than %d entries", MaxImportEntries)
	}
	for _, f := range zr.File {
		if why := unsafeEntry(f.Name); why != "" {
			return nil, badRequest("unsafe entry %q in the ZIP file (%s); nothing was imported", f.Name, why)
		}
	}

	in := &incoming{sets: map[string][]byte{}, media: map[string][]byte{}}
	leaveOut := func(name, format string, args ...any) {
		in.problems = append(in.problems, content.Problem{File: name, Message: "left out: " + fmt.Sprintf(format, args...)})
	}
	// Windows file names ignore case: two entries differing only in case
	// would end up in one file.
	seen := map[string]string{}
	var total int64
	for _, f := range zr.File {
		name := f.Name
		if strings.HasSuffix(name, "/") {
			continue // folder entry
		}
		dir, base, _ := strings.Cut(name, "/")
		if base == "" || strings.Contains(base, "/") || (dir != "sets" && dir != "media") {
			leaveOut(name, "only sets/<file> and media/<file> are imported")
			continue
		}
		if !f.Mode().IsRegular() {
			leaveOut(name, "not a regular file")
			continue
		}
		var limit int64
		switch {
		case dir == "sets" && ValidSetName(base):
			limit = content.MaxSetFileSize
		case dir == "sets":
			leaveOut(name, "not a set file name (.yaml, .yml)")
			continue
		case !content.ValidMediaName(base) || mediaKind(base) == "":
			leaveOut(name, "invalid media file name (A-Z a-z 0-9 . _ -, extension one of: %s %s)",
				strings.Join(content.ImageExtensions, " "), strings.Join(content.AudioExtensions, " "))
			continue
		case mediaKind(base) == "audio":
			limit = MaxAudioSize
		default:
			limit = MaxImageSize
		}
		key := strings.ToLower(name)
		if prev, dup := seen[key]; dup {
			leaveOut(name, "same name as %s", prev)
			continue
		}
		seen[key] = name

		rc, err := f.Open()
		if err != nil {
			leaveOut(name, "cannot read: %v", err)
			continue
		}
		b, err := io.ReadAll(io.LimitReader(rc, limit+1))
		rc.Close()
		if err != nil {
			leaveOut(name, "cannot read: %v", err)
			continue
		}
		if int64(len(b)) > limit {
			leaveOut(name, "larger than %d MiB", limit>>20)
			continue
		}
		if total += int64(len(b)); total > MaxImportSize {
			return nil, &TooLargeError{Limit: MaxImportSize}
		}
		if dir == "sets" {
			in.sets[base] = b
			continue
		}
		if err := checkMediaContent(base, b); err != nil {
			leaveOut(name, "%v", err)
			continue
		}
		in.media[base] = b
	}
	if len(in.sets) == 0 {
		return nil, badRequest("the ZIP file has no set files (sets/*.yaml)")
	}
	return in, nil
}
