package server

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"time"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// SetSummary is a set without its questions, for lists.
type SetSummary struct {
	ID              string         `json:"id"`
	Title           string         `json:"title"`
	Level           string         `json:"level"`
	DefaultLanguage string         `json:"defaultLanguage"`
	QuestionCount   int            `json:"questionCount"`
	GroupCount      int            `json:"groupCount"`
	Sections        map[string]int `json:"sections"` // questions per section
}

// LibraryResponse is returned by GET /api/sets and POST /api/reload.
type LibraryResponse struct {
	Sets     []SetSummary      `json:"sets"`
	Problems []content.Problem `json:"problems"`
	LoadedAt time.Time         `json:"loadedAt"`
}

// summarize lists the sets. Exam, verb, and adjective list problems (File
// "exams/...", "verbs/...", "adjectives/...") join the set problems, so the
// UI shows all load errors in one place.
func summarize(lib *content.Library, exams *content.Exams, words *content.Words) LibraryResponse {
	problems := lib.Problems
	if exams != nil && len(exams.Problems) > 0 {
		problems = append(slices.Clip(problems), exams.Problems...)
	}
	if words != nil {
		problems = append(slices.Clip(problems), words.Verbs.Problems...)
		problems = append(slices.Clip(problems), words.Adjectives.Problems...)
	}
	out := LibraryResponse{Sets: make([]SetSummary, 0, len(lib.Sets)), Problems: problems, LoadedAt: lib.LoadedAt}
	for _, s := range lib.Sets {
		sum := SetSummary{
			ID: s.ID, Title: s.Title, Level: s.Level, DefaultLanguage: s.DefaultLanguage,
			QuestionCount: s.QuestionCount(), GroupCount: len(s.Groups), Sections: map[string]int{},
		}
		for _, q := range s.Questions {
			sum.Sections[q.Section]++
		}
		for _, g := range s.Groups {
			sum.Sections[g.Section] += len(g.Questions)
		}
		out.Sets = append(out.Sets, sum)
	}
	return out
}

func (s *Server) handleSets(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, summarize(s.content.Library(), s.currentExams(), s.currentWords()))
}

func (s *Server) currentExams() *content.Exams {
	if s.exams == nil {
		return nil
	}
	return s.exams.Exams()
}

func (s *Server) currentWords() *content.Words {
	if s.words == nil {
		return nil
	}
	return s.words.Words()
}

// handleVerbs returns all loaded verb lists with their problems.
func (s *Server) handleVerbs(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.words.Words().Verbs)
}

// handleAdjectives returns all loaded adjective lists with their problems.
func (s *Server) handleAdjectives(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.words.Words().Adjectives)
}

// handleExams returns all loaded exam structures with their problems.
func (s *Server) handleExams(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.exams.Exams())
}

func (s *Server) handleSet(w http.ResponseWriter, r *http.Request) {
	set := s.content.Library().Set(r.PathValue("id"))
	if set == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "set not found"})
		return
	}
	writeJSON(w, http.StatusOK, set)
}

func (s *Server) handleReload(w http.ResponseWriter, _ *http.Request) {
	lib := s.content.Reload()
	s.log.Info("sets reloaded", "sets", len(lib.Sets), "problems", len(lib.Problems))
	var exams *content.Exams
	if s.exams != nil {
		exams = s.exams.Reload()
		s.log.Info("exams reloaded", "exams", len(exams.Exams), "problems", len(exams.Problems))
	}
	var words *content.Words
	if s.words != nil {
		words = s.words.Reload()
		s.log.Info("verbs reloaded", "lists", len(words.Verbs.Lists), "problems", len(words.Verbs.Problems))
		s.log.Info("adjectives reloaded", "lists", len(words.Adjectives.Lists), "problems", len(words.Adjectives.Problems))
	}
	writeJSON(w, http.StatusOK, summarize(lib, exams, words))
}

var mediaTypes = map[string]string{
	".mp3":  "audio/mpeg",
	".ogg":  "audio/ogg",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
}

// svgPolicy stops scripts and external loads inside SVG files opened
// directly. In the app they are shown with <img>, which runs no scripts.
const svgPolicy = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

// handleMedia serves one file from media/. Two guards against path
// traversal: the name must be a plain file name (ValidMediaName), and the
// file is opened through os.Root, which refuses to leave the directory.
func (s *Server) handleMedia(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	ct, known := mediaTypes[path.Ext(name)]
	if !content.ValidMediaName(name) || !known {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid media file name"})
		return
	}
	root, err := os.OpenRoot(s.mediaDir)
	if err != nil {
		s.log.Error("open media folder", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "media folder unavailable"})
		return
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		status := http.StatusNotFound
		if !errors.Is(err, fs.ErrNotExist) {
			s.log.Warn("open media file", "name", name, "err", err)
		}
		writeJSON(w, status, map[string]string{"error": "media file not found"})
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "media file not found"})
		return
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-cache") // files can be replaced (admin, milestone 4)
	if ct == "image/svg+xml" {
		h.Set("Content-Security-Policy", svgPolicy)
	}
	http.ServeContent(w, r, name, info.ModTime(), f) // supports range requests for audio seeking
}
