package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/djlauk/jlpt-prep/internal/settings"
)

func newSettingsServer(t *testing.T) (*Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), settings.FileName)
	return New(Options{Settings: settings.NewStore(path)}), path
}

func settingsRequest(srv *Server, method, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := newRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func decodeState(t *testing.T, rec *httptest.ResponseRecorder) settings.State {
	t.Helper()
	var st settings.State
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	return st
}

const validSettingsJSON = `{"language":"de","theme":"dark","furigana":false,"sprintCount":20,"statsWindow":50}`

func TestSettingsGetDefaults(t *testing.T) {
	srv, _ := newSettingsServer(t)
	rec := settingsRequest(srv, http.MethodGet, "/api/settings", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET = %d", rec.Code)
	}
	st := decodeState(t, rec)
	if st.Exists || st.Settings != settings.Defaults() || st.Problems == nil || len(st.Problems) != 0 {
		t.Fatalf("state = %+v", st)
	}
}

func TestSettingsPutThenGet(t *testing.T) {
	srv, path := newSettingsServer(t)
	rec := settingsRequest(srv, http.MethodPut, "/api/settings", validSettingsJSON)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT = %d %s", rec.Code, rec.Body)
	}
	want := settings.Settings{Language: "de", Theme: "dark", Furigana: false, SprintCount: 20, StatsWindow: 50}
	if st := decodeState(t, rec); !st.Exists || st.Settings != want {
		t.Fatalf("PUT state = %+v", st)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "sprint_count: 20") {
		t.Fatalf("file = %q, %v", data, err)
	}
	// A fresh server on the same file, as after a restart or from another browser.
	srv2 := New(Options{Settings: settings.NewStore(path)})
	if st := decodeState(t, settingsRequest(srv2, http.MethodGet, "/api/settings", "")); st.Settings != want {
		t.Fatalf("GET after restart = %+v", st)
	}
}

func TestSettingsPutRejects(t *testing.T) {
	for name, body := range map[string]string{
		"invalid JSON":   `{"language":`,
		"unknown field":  `{"language":"de","theme":"dark","furigana":false,"sprintCount":20,"statsWindow":50,"color":"red"}`,
		"missing field":  `{"language":"de","theme":"dark","furigana":false}`,
		"bad language":   `{"language":"jp","theme":"dark","furigana":false,"sprintCount":20,"statsWindow":50}`,
		"bad theme":      `{"language":"de","theme":"neon","furigana":false,"sprintCount":20,"statsWindow":50}`,
		"bad count":      `{"language":"de","theme":"dark","furigana":false,"sprintCount":0,"statsWindow":50}`,
		"wrong type":     `{"language":"de","theme":"dark","furigana":"no","sprintCount":20,"statsWindow":50}`,
		"snake_case key": `{"language":"de","theme":"dark","furigana":false,"sprint_count":20}`,
	} {
		srv, path := newSettingsServer(t)
		if rec := settingsRequest(srv, http.MethodPut, "/api/settings", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: PUT = %d, want 400", name, rec.Code)
		}
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s: file was written", name)
		}
	}
}

func TestSettingsPutRequiresJSON(t *testing.T) {
	srv, _ := newSettingsServer(t)
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodPut, "/api/settings", strings.NewReader(validSettingsJSON))
	req.Header.Set("Content-Type", "text/plain")
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("PUT text/plain = %d, want 415", rec.Code)
	}
}

func TestSettingsBrokenFile(t *testing.T) {
	srv, path := newSettingsServer(t)
	broken := "language: de\nsprint_count: lots\n"
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}

	st := decodeState(t, settingsRequest(srv, http.MethodGet, "/api/settings", ""))
	if !st.Exists || len(st.Problems) != 1 || st.Problems[0].Line != 2 || st.Settings.Language != "de" {
		t.Fatalf("GET state = %+v", st)
	}

	rec := settingsRequest(srv, http.MethodPut, "/api/settings", validSettingsJSON)
	if rec.Code != http.StatusConflict {
		t.Fatalf("PUT without overwrite = %d, want 409", rec.Code)
	}
	if st := decodeState(t, rec); len(st.Problems) != 1 {
		t.Fatalf("409 body lacks problems: %s", rec.Body)
	}
	if data, _ := os.ReadFile(path); string(data) != broken {
		t.Fatalf("broken file changed: %q", data)
	}

	rec = settingsRequest(srv, http.MethodPut, "/api/settings?overwrite=true", validSettingsJSON)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT with overwrite = %d %s", rec.Code, rec.Body)
	}
	if st := decodeState(t, rec); len(st.Problems) != 0 || st.Settings.SprintCount != 20 {
		t.Fatalf("after overwrite: %+v", st)
	}
}

func TestSettingsCrossSiteRejected(t *testing.T) {
	srv, path := newSettingsServer(t)
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodPut, "/api/settings", strings.NewReader(validSettingsJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site PUT = %d, want 403", rec.Code)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("file was written")
	}
}

func TestSettingsAPIDisabledWithoutStore(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().Handler().ServeHTTP(rec, newRequest(http.MethodGet, "/api/settings", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET = %d, want 404", rec.Code)
	}
}
