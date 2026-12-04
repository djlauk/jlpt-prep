package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/djlauk/jlpt-prep/internal/content"
)

const testExam = `schema: 1
title: { en: "Exam" }
level: N4
parts:
  - id: all
    title: { en: "All" }
    minutes: 5
    questions: { grammar: 1, listening: 2 }
scoring:
  pass_total: 10
  sections:
    - id: all
      title: { en: "All" }
      sections: [grammar, listening]
      max: 20
      pass: 5
`

type examFixture struct {
	dir string
	srv *Server
}

func newExamFixture(t *testing.T) examFixture {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"sets", "media", "exams"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(dir, "sets", "test.yaml"), testSet)
	write(t, filepath.Join(dir, "media", "a.mp3"), "ID3")
	write(t, filepath.Join(dir, "exams", "n4.yaml"), testExam)
	write(t, filepath.Join(dir, "exams", "broken.yaml"), "schema: 1\n")
	srv := New(Options{
		Content:  content.NewStore(filepath.Join(dir, "sets"), filepath.Join(dir, "media")),
		Exams:    content.NewExamStore(filepath.Join(dir, "exams")),
		MediaDir: filepath.Join(dir, "media"),
	})
	return examFixture{dir: dir, srv: srv}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (f examFixture) do(method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	f.srv.Handler().ServeHTTP(rec, newRequest(method, target, nil))
	return rec
}

func TestExamsEndpoint(t *testing.T) {
	f := newExamFixture(t)
	rec := f.do(http.MethodGet, "/api/exams")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		Exams []struct {
			ID         string            `json:"id"`
			Title      map[string]string `json:"title"`
			AudioPlays int               `json:"audioPlays"`
			Parts      []struct {
				ID        string `json:"id"`
				Minutes   int    `json:"minutes"`
				Questions []struct {
					Section string `json:"section"`
					Count   int    `json:"count"`
				} `json:"questions"`
			} `json:"parts"`
			Scoring struct {
				PassTotal int `json:"passTotal"`
			} `json:"scoring"`
		} `json:"exams"`
		Problems []content.Problem `json:"problems"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Exams) != 1 {
		t.Fatalf("exams = %+v", got.Exams)
	}
	e := got.Exams[0]
	if e.ID != "n4.yaml" || e.Title["en"] != "Exam" || e.AudioPlays != 1 || e.Scoring.PassTotal != 10 ||
		len(e.Parts) != 1 || e.Parts[0].Minutes != 5 || len(e.Parts[0].Questions) != 2 ||
		e.Parts[0].Questions[1].Section != "listening" || e.Parts[0].Questions[1].Count != 2 {
		t.Errorf("exam = %+v", e)
	}
	if len(got.Problems) == 0 || got.Problems[0].File != "exams/broken.yaml" {
		t.Errorf("problems = %+v", got.Problems)
	}
}

func TestExamProblemsInSetListAndReload(t *testing.T) {
	f := newExamFixture(t)
	examProblems := func(rec *httptest.ResponseRecorder) int {
		t.Helper()
		var got LibraryResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, p := range got.Problems {
			if p.File == "exams/broken.yaml" {
				n++
			}
		}
		return n
	}
	if n := examProblems(f.do(http.MethodGet, "/api/sets")); n == 0 {
		t.Fatal("exam problems missing from GET /api/sets")
	}
	write(t, filepath.Join(f.dir, "exams", "broken.yaml"), testExam)
	if n := examProblems(f.do(http.MethodPost, "/api/reload")); n != 0 {
		t.Fatalf("reload kept %d exam problems", n)
	}
	var exams struct {
		Exams []map[string]any `json:"exams"`
	}
	if err := json.Unmarshal(f.do(http.MethodGet, "/api/exams").Body.Bytes(), &exams); err != nil {
		t.Fatal(err)
	}
	if len(exams.Exams) != 2 {
		t.Fatalf("after reload: %d exams, want 2", len(exams.Exams))
	}
}

func TestExamsDisabledWithoutStore(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().Handler().ServeHTTP(rec, newRequest(http.MethodGet, "/api/exams", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
