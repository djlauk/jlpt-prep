package content

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// MaxSetFileSize limits a single set file. Larger files are skipped.
const MaxSetFileSize = 10 << 20

// Library is the result of loading all sets.
type Library struct {
	Sets     []*Set    `json:"sets"`
	Problems []Problem `json:"problems"`
	LoadedAt time.Time `json:"loadedAt"`
}

// Set returns the set with the given ID (file name), or nil.
func (l *Library) Set(id string) *Set {
	for _, s := range l.Sets {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// IsSetFile reports whether name is loaded as a set file.
func IsSetFile(name string) bool {
	if strings.HasPrefix(name, ".") {
		return false
	}
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".yaml" || ext == ".yml"
}

// Load reads all set files from setsDir in name order and checks media
// references against mediaDir. It never fails: unreadable directories and
// files become problems. Files are only read, never changed.
func Load(setsDir, mediaDir string) *Library {
	lib := &Library{Sets: []*Set{}, Problems: []Problem{}, LoadedAt: time.Now()}
	media, err := listFiles(mediaDir)
	if err != nil {
		lib.Problems = append(lib.Problems, Problem{File: "media/", Message: fmt.Sprintf("cannot read media folder: %v", err)})
	}
	opts := ParseOptions{MediaExists: func(name string) bool { return media[name] }}

	entries, err := os.ReadDir(setsDir)
	if err != nil {
		lib.Problems = append(lib.Problems, Problem{File: "sets/", Message: fmt.Sprintf("cannot read sets folder: %v", err)})
		return lib
	}
	for _, e := range entries { // os.ReadDir sorts by name
		name := e.Name()
		if !e.Type().IsRegular() || !IsSetFile(name) {
			continue
		}
		data, err := readLimited(filepath.Join(setsDir, name))
		if err != nil {
			lib.Problems = append(lib.Problems, Problem{File: name, Message: err.Error()})
			continue
		}
		set, problems := ParseSet(name, data, opts)
		lib.Problems = append(lib.Problems, problems...)
		if set != nil {
			lib.Sets = append(lib.Sets, set)
		}
	}
	lib.Problems = append(lib.Problems, dropDuplicateIDs(lib.Sets)...)
	return lib
}

func readLimited(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read file: %w", err)
	}
	if info.Size() > MaxSetFileSize {
		return nil, fmt.Errorf("file is too large (%d bytes, max %d)", info.Size(), MaxSetFileSize)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read file: %w", err)
	}
	return data, nil
}

func listFiles(dir string) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return map[string]bool{}, err
	}
	m := make(map[string]bool, len(entries))
	for _, e := range entries {
		if e.Type().IsRegular() {
			m[e.Name()] = true
		}
	}
	return m, nil
}

type location struct {
	fileIdx int
	file    string
	line    int
}

func (a location) before(b location) bool {
	return cmp.Or(cmp.Compare(a.fileIdx, b.fileIdx), cmp.Compare(a.line, b.line)) < 0
}

// dropDuplicateIDs keeps the first occurrence of every ID (file name order,
// then position in the file) and removes later ones. Groups and questions
// share one namespace. A group left without questions is removed.
func dropDuplicateIDs(sets []*Set) []Problem {
	first := map[string]location{}
	see := func(id string, loc location) {
		if f, ok := first[id]; !ok || loc.before(f) {
			first[id] = loc
		}
	}
	for i, s := range sets {
		for _, q := range s.Questions {
			see(q.ID, location{i, s.ID, q.Line})
		}
		for _, g := range s.Groups {
			see(g.ID, location{i, s.ID, g.Line})
			for _, q := range g.Questions {
				see(q.ID, location{i, s.ID, q.Line})
			}
		}
	}

	var problems []Problem
	keep := func(id string, loc location) bool {
		f := first[id]
		if f == loc {
			return true
		}
		problems = append(problems, Problem{File: loc.file, Line: loc.line,
			Message: fmt.Sprintf("duplicate id %q (first used in %s line %d); skipped", id, f.file, f.line)})
		return false
	}
	for i, s := range sets {
		s.Questions = slices.DeleteFunc(s.Questions, func(q Question) bool {
			return !keep(q.ID, location{i, s.ID, q.Line})
		})
		groups := s.Groups[:0]
		for _, g := range s.Groups {
			if !keep(g.ID, location{i, s.ID, g.Line}) {
				continue
			}
			g.Questions = slices.DeleteFunc(g.Questions, func(q Question) bool {
				return !keep(q.ID, location{i, s.ID, q.Line})
			})
			if len(g.Questions) > 0 {
				groups = append(groups, g)
			}
		}
		s.Groups = groups
	}
	return problems
}

// Store holds the current library and reloads it on request. Safe for
// concurrent use.
type Store struct {
	setsDir, mediaDir string
	mu                sync.RWMutex
	lib               *Library
}

// NewStore loads the library from setsDir and mediaDir.
func NewStore(setsDir, mediaDir string) *Store {
	s := &Store{setsDir: setsDir, mediaDir: mediaDir}
	s.Reload()
	return s
}

// Library returns the current library. Callers must not modify it.
func (s *Store) Library() *Library {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lib
}

// Reload reads all sets again and replaces the library.
func (s *Store) Reload() *Library {
	lib := Load(s.setsDir, s.mediaDir)
	s.mu.Lock()
	s.lib = lib
	s.mu.Unlock()
	return lib
}
