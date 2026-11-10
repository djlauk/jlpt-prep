package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/djlauk/jlpt-prep/internal/content"
)

const testSet = `schema: 1
title: Test set
level: N4
default_language: en
questions:
  - id: q-grammar
    section: grammar
    prompt: x
    options: [a, b, c]
    answer: 1
groups:
  - id: g-listen
    section: listening
    audio: { file: a.mp3 }
    questions:
      - id: q-l1
        options: [A, B, C]
        answer: 1
      - id: q-l2
        options: [A, B, C]
        answer: 2
`

type contentFixture struct {
	dir string
	srv *Server
}

func newContentFixture(t *testing.T) contentFixture {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"data/sets/test.yaml":   testSet,
		"data/sets/broken.yaml": "schema: [\n",
		"data/media/a.mp3":      "ID3 fake audio",
		"data/media/pic.svg":    `<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"data/media/info.txt":   "not media",
		"secret.mp3":            "outside the media folder",
		"data/secret.png":       "outside the media folder",
	}
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "data", "media", "dir.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	media := filepath.Join(dir, "data", "media")
	store := content.NewStore(filepath.Join(dir, "data", "sets"), media)
	return contentFixture{dir: dir, srv: New(Options{Content: store, MediaDir: media})}
}

func (f contentFixture) do(method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, target, nil)
	f.srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestSetsEndpoint(t *testing.T) {
	f := newContentFixture(t)
	rec := f.do(http.MethodGet, "/api/sets")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got LibraryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Sets) != 1 {
		t.Fatalf("sets = %+v", got.Sets)
	}
	s := got.Sets[0]
	if s.ID != "test.yaml" || s.QuestionCount != 3 || s.GroupCount != 1 ||
		s.Sections["grammar"] != 1 || s.Sections["listening"] != 2 {
		t.Errorf("summary = %+v", s)
	}
	if len(got.Problems) != 1 || got.Problems[0].File != "broken.yaml" || got.Problems[0].Line == 0 {
		t.Errorf("problems = %+v", got.Problems)
	}
	if got.LoadedAt.IsZero() {
		t.Error("loadedAt missing")
	}
}

func TestSetEndpoint(t *testing.T) {
	f := newContentFixture(t)
	rec := f.do(http.MethodGet, "/api/sets/test.yaml")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["id"] != "test.yaml" || got["defaultLanguage"] != "en" {
		t.Errorf("set = %v", got)
	}
	groups := got["groups"].([]any)
	q := groups[0].(map[string]any)["questions"].([]any)[0].(map[string]any)
	if q["shuffle"] != false || q["section"] != "listening" {
		t.Errorf("listening question = %v", q)
	}
	if _, ok := q["Line"]; ok {
		t.Error("internal Line field leaked into JSON")
	}

	if rec := f.do(http.MethodGet, "/api/sets/nope.yaml"); rec.Code != http.StatusNotFound {
		t.Errorf("unknown set: status = %d", rec.Code)
	}
}

func TestReloadEndpoint(t *testing.T) {
	f := newContentFixture(t)
	if err := os.WriteFile(filepath.Join(f.dir, "data", "sets", "broken.yaml"),
		[]byte(strings.ReplaceAll(testSet, "q-", "r-")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Still the old state before reload; also wrong method.
	if rec := f.do(http.MethodGet, "/api/reload"); rec.Code == http.StatusOK {
		t.Error("GET /api/reload succeeded")
	}
	rec := f.do(http.MethodPost, "/api/reload")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got LibraryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	// g-listen is now a duplicate; its questions r-l1/r-l2 drop with it.
	if len(got.Sets) != 2 || len(got.Problems) != 1 || !strings.Contains(got.Problems[0].Message, "duplicate id") {
		t.Errorf("after reload: %+v", got)
	}
}

func TestMediaEndpoint(t *testing.T) {
	f := newContentFixture(t)
	rec := f.do(http.MethodGet, "/api/media/a.mp3")
	if rec.Code != http.StatusOK || rec.Body.String() != "ID3 fake audio" {
		t.Fatalf("status = %d, body = %q", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "audio/mpeg" {
		t.Errorf("Content-Type = %q", ct)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("nosniff missing")
	}

	rec = f.do(http.MethodGet, "/api/media/pic.svg")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("svg: status %d, CSP %q", rec.Code, rec.Header().Get("Content-Security-Policy"))
	}
}

func TestMediaRange(t *testing.T) {
	f := newContentFixture(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/media/a.mp3", nil)
	req.Header.Set("Range", "bytes=0-2")
	f.srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "ID3" {
		t.Errorf("range: status %d, body %q", rec.Code, rec.Body)
	}
}

func TestMediaPathTraversal(t *testing.T) {
	f := newContentFixture(t)
	targets := []string{
		"/api/media/../secret.png",
		"/api/media/..%2Fsecret.png",
		"/api/media/..%2F..%2Fsecret.mp3",
		"/api/media/..%5C..%5Csecret.mp3",
		"/api/media/%2E%2E%2Fsecret.png",
		"/api/media/..\\secret.png",
		"/api/media/C:%5Csecret.mp3",
		"/api/media/%2Fetc%2Fpasswd.png",
		"/api/media/.hidden.png",
		"/api/media/info.txt",
		"/api/media/dir.png",
		"/api/media/missing.mp3",
		"/api/media/a.mp3%00.png",
		"/api/media/",
	}
	for _, target := range targets {
		rec := f.do(http.MethodGet, target)
		t.Logf("%s -> %d", target, rec.Code)
		if rec.Code == http.StatusOK {
			t.Errorf("%s: served (%q)", target, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "outside the media folder") {
			t.Errorf("%s: leaked file outside media/", target)
		}
	}
}

func TestContentAPIDisabledWithoutStore(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sets", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d", rec.Code)
	}
}

// TestMediaHandlerDecodedNames bypasses the mux, which already cleans many
// paths, and feeds decoded names straight to the handler.
func TestMediaHandlerDecodedNames(t *testing.T) {
	f := newContentFixture(t)
	for _, name := range []string{"../secret.png", "../../secret.mp3", `..\..\secret.mp3`, "/secret.mp3", `C:\secret.mp3`, ".."} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/media/x", nil)
		req.SetPathValue("name", name)
		f.srv.handleMedia(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: status %d, want 400", name, rec.Code)
		}
	}
}
