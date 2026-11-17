package editor

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// Export writes a ZIP with the given set files (sets/<file>, original bytes)
// and the media files they reference (media/<file>). Referenced files that
// are missing are left out; the load problems list them already.
func (e *Editor) Export(w io.Writer, sets []string) error {
	if len(sets) == 0 {
		return badRequest("choose at least one set")
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	files := map[string][]byte{}
	var media []string
	for _, name := range sets {
		if _, ok := files[name]; ok {
			continue
		}
		data, err := e.read(name)
		if err != nil {
			return err
		}
		doc, err := parseDoc(data)
		if err != nil {
			// Without a node tree the media it needs are unknown.
			return &ReadOnlyError{Reason: fmt.Sprintf("%s has a YAML syntax error; fix it before exporting", name)}
		}
		files[name] = data
		walkMedia(doc.Content[0], "", func(f *yaml.Node, _ string) {
			if content.ValidMediaName(f.Value) && !slices.Contains(media, f.Value) {
				media = append(media, f.Value)
			}
		})
	}
	slices.Sort(media)

	zw := zip.NewWriter(w)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		fw, err := zw.CreateHeader(&zip.FileHeader{Name: "sets/" + n, Method: zip.Deflate})
		if err != nil {
			return fmt.Errorf("export: %w", err)
		}
		if _, err := fw.Write(files[n]); err != nil {
			return fmt.Errorf("export: %w", err)
		}
	}
	for _, n := range media {
		if err := addMediaEntry(zw, filepath.Join(e.opts.MediaDir, n), n); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("export: %w", err)
	}
	return nil
}

// addMediaEntry stores one media file without compression (images and audio
// are compressed already). A missing file is skipped.
func addMediaEntry(zw *zip.Writer, path, name string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("export %s: %w", name, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("export %s: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	fw, err := zw.CreateHeader(&zip.FileHeader{Name: "media/" + name, Method: zip.Store})
	if err != nil {
		return fmt.Errorf("export %s: %w", name, err)
	}
	if _, err := io.Copy(fw, f); err != nil {
		return fmt.Errorf("export %s: %w", name, err)
	}
	return nil
}

// SetFile returns the original bytes of one set file (single YAML export).
func (e *Editor) SetFile(name string) ([]byte, error) {
	return e.read(name)
}
