package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/djlauk/jlpt-prep/internal/events"
)

// newRequest is httptest.NewRequest with a loopback Host. httptest defaults
// to example.com, which the server rejects (DNS rebinding guard).
func newRequest(method, target string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, target, body)
	req.Host = Host + ":4747"
	return req
}

func TestIsLoopbackHost(t *testing.T) {
	for host, want := range map[string]bool{
		"127.0.0.1":           true,
		"127.0.0.1:4747":      true,
		"127.0.0.1:5173":      true,
		"localhost:4747":      true,
		"LOCALHOST":           true,
		"[::1]:4747":          true,
		"":                    false,
		"example.com":         false,
		"evil.test:4747":      false,
		"127.0.0.1.evil.test": false,
		"localhost.evil.test": false,
		"127.0.0.2:4747":      false,
	} {
		if got := isLoopbackHost(host); got != want {
			t.Errorf("isLoopbackHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestForeignHostRejected(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		rec := httptest.NewRecorder()
		req := newRequest(method, "/api/health", nil)
		req.Host = "rebind.evil.test:4747"
		newTestServer().Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusMisdirectedRequest {
			t.Errorf("%s with foreign host = %d, want %d", method, rec.Code, http.StatusMisdirectedRequest)
		}
	}
}

func guardServer(t *testing.T) http.Handler {
	t.Helper()
	path := filepath.Join(t.TempDir(), events.FileName)
	return New(Options{Events: events.NewLog(path)}).Handler()
}

func postEvents(h http.Handler, headers map[string]string) int {
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodPost, "/api/events", strings.NewReader(`{"events":[`+eventJSON+`]}`))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestCrossSiteWriteRejected(t *testing.T) {
	h := guardServer(t)
	for name, headers := range map[string]map[string]string{
		"cross-site fetch":      {"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.test"},
		"same-site other port":  {"Sec-Fetch-Site": "same-site", "Origin": "http://127.0.0.1:9999"},
		"foreign origin only":   {"Origin": "https://evil.test"},
		"null origin (sandbox)": {"Origin": "null"},
	} {
		if code := postEvents(h, headers); code != http.StatusForbidden {
			t.Errorf("%s: POST = %d, want 403", name, code)
		}
	}
}

func TestSameOriginWriteAllowed(t *testing.T) {
	h := guardServer(t)
	for name, headers := range map[string]map[string]string{
		"same-origin":         {"Sec-Fetch-Site": "same-origin", "Origin": "http://127.0.0.1:4747"},
		"origin matches host": {"Origin": "http://127.0.0.1:4747"},
		"typed by user":       {"Sec-Fetch-Site": "none"},
		"no browser (curl)":   {},
	} {
		if code := postEvents(h, headers); code != http.StatusOK {
			t.Errorf("%s: POST = %d, want 200", name, code)
		}
	}
}

func TestCrossSiteReadAllowed(t *testing.T) {
	// Reads are safe methods; the browser's same-origin policy keeps the
	// response from the foreign page.
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	newTestServer().Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("cross-site GET = %d, want 200", rec.Code)
	}
}

func TestCrossSiteReloadRejected(t *testing.T) {
	f := newContentFixture(t)
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodPost, "/api/reload", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	f.srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST /api/reload = %d, want 403", rec.Code)
	}
}
