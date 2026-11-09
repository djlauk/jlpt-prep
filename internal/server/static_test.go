package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func staticServer() http.Handler {
	static := fstest.MapFS{
		"index.html":             {Data: []byte("<!doctype html><title>app</title>")},
		"assets/index-abc123.js": {Data: []byte("console.log(1)")},
		"assets/KleeOne-x.woff2": {Data: []byte("wOF2")},
	}
	return New(Options{Info: Info{Mode: ModeServer}, Static: static}).Handler()
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestStaticIndex(t *testing.T) {
	rec := get(staticServer(), "/")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<title>app</title>") {
		t.Fatalf("GET / = %d %q", rec.Code, rec.Body)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("index Cache-Control = %q", cc)
	}
}

func TestStaticAssetsCachedAndTyped(t *testing.T) {
	h := staticServer()
	rec := get(h, "/assets/index-abc123.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("asset Cache-Control = %q", cc)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("js Content-Type = %q", ct)
	}
	if ct := get(h, "/assets/KleeOne-x.woff2").Header().Get("Content-Type"); ct != "font/woff2" {
		t.Errorf("woff2 Content-Type = %q", ct)
	}
}

func TestStaticUnknownPathIs404(t *testing.T) {
	if rec := get(staticServer(), "/nope"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d", rec.Code)
	}
}

func TestStaticNoTraversal(t *testing.T) {
	h := staticServer()
	for _, p := range []string{"/../go.mod", "/assets/../../go.mod", "/%2e%2e/go.mod"} {
		rec := get(h, p)
		if rec.Code == http.StatusOK && !strings.Contains(rec.Body.String(), "<title>app</title>") {
			t.Errorf("%s served %q", p, rec.Body)
		}
	}
}

func TestAPIStillWinsOverStatic(t *testing.T) {
	h := staticServer()
	if rec := get(h, "/api/info"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"mode":"server"`) {
		t.Errorf("GET /api/info = %d %q", rec.Code, rec.Body)
	}
	if rec := get(h, "/api/nope"); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "not found") {
		t.Errorf("GET /api/nope = %d %q", rec.Code, rec.Body)
	}
}
