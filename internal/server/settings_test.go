package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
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

const validMiniExamJSON = `{"order":["listening","reading","grammar","vocabulary"],"vocabulary":5,"grammar":6,"reading":0,"listening":2}`

const validSettingsJSON = `{"language":"de","theme":"dark","furigana":false,"sprintCount":20,"statsWindow":50,` +
	`"miniExam":` + validMiniExamJSON + `,"audioPlays":3,` +
	`"conjugation":` + validConjugationJSON + `}`

const validConjugationJSON = `{"verbs":{"enabled":true,"levels":["N4"],"forms":["te","potential"]},` +
	`"adjectives":{"enabled":false,"levels":["N5"],"forms":["adj_te"]},"count":15,"feedback":"end"}`

func TestSettingsGetDefaults(t *testing.T) {
	srv, _ := newSettingsServer(t)
	rec := settingsRequest(srv, http.MethodGet, "/api/settings", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET = %d", rec.Code)
	}
	st := decodeState(t, rec)
	if st.Exists || !reflect.DeepEqual(st.Settings, settings.Defaults()) || st.Problems == nil || len(st.Problems) != 0 {
		t.Fatalf("state = %+v", st)
	}
}

func TestSettingsPutThenGet(t *testing.T) {
	srv, path := newSettingsServer(t)
	rec := settingsRequest(srv, http.MethodPut, "/api/settings", validSettingsJSON)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT = %d %s", rec.Code, rec.Body)
	}
	want := settings.Settings{
		Language: "de", Theme: "dark", Furigana: false, SprintCount: 20, StatsWindow: 50,
		MiniExam: settings.MiniExam{
			Order:      [4]string{"listening", "reading", "grammar", "vocabulary"},
			Vocabulary: 5, Grammar: 6, Reading: 0, Listening: 2,
		},
		AudioPlays: 3,
		Conjugation: settings.Conjugation{
			Verbs:      settings.ConjugationKind{Enabled: true, Levels: []string{"N4"}, Forms: []string{"te", "potential"}},
			Adjectives: settings.ConjugationKind{Enabled: false, Levels: []string{"N5"}, Forms: []string{"adj_te"}},
			Count:      15, Feedback: "end",
		},
	}
	if st := decodeState(t, rec); !st.Exists || !reflect.DeepEqual(st.Settings, want) {
		t.Fatalf("PUT state = %+v", st)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "sprint_count: 20") {
		t.Fatalf("file = %q, %v", data, err)
	}
	// A fresh server on the same file, as after a restart or from another browser.
	srv2 := New(Options{Settings: settings.NewStore(path)})
	if st := decodeState(t, settingsRequest(srv2, http.MethodGet, "/api/settings", "")); !reflect.DeepEqual(st.Settings, want) {
		t.Fatalf("GET after restart = %+v", st)
	}
}

func TestSettingsPutRejects(t *testing.T) {
	// Each body differs from validSettingsJSON in one place only.
	change := func(old, new string) string {
		if !strings.Contains(validSettingsJSON, old) {
			t.Fatalf("validSettingsJSON has no %q", old)
		}
		return strings.Replace(validSettingsJSON, old, new, 1)
	}
	for name, body := range map[string]string{
		"invalid JSON":         `{"language":`,
		"unknown field":        change(`"audioPlays":3,`, `"audioPlays":3,"color":"red",`),
		"missing conjugation":  change(`,"conjugation":`+validConjugationJSON, ``),
		"old flat conjugation": change(validConjugationJSON, `{"levels":["N4"],"forms":["te"],"adjectiveLevels":["N5"],"adjectiveForms":[],"count":15,"feedback":"end"}`),
		"missing conj count":   change(`,"count":15`, ``),
		"missing adjectives":   change(`"adjectives":{"enabled":false,"levels":["N5"],"forms":["adj_te"]},`, ``),
		"missing adj forms":    change(`,"forms":["adj_te"]`, ``),
		"missing enabled":      change(`"enabled":true,`, ``),
		"enabled not a bool":   change(`"enabled":true`, `"enabled":"yes"`),
		"bad conj form":        change(`"potential"`, `"future"`),
		"verb form for adj":    change(`["adj_te"]`, `["te"]`),
		"empty conj levels":    change(`["N4"]`, `[]`),
		"nothing enabled":      change(`"enabled":true`, `"enabled":false`),
		"missing field":        `{"language":"de","theme":"dark","furigana":false}`,
		"missing audio plays":  change(`,"audioPlays":3`, ``),
		"missing exam count":   change(`"reading":0,`, ``),
		"bad language":         change(`"de"`, `"jp"`),
		"bad theme":            change(`"dark"`, `"neon"`),
		"bad count":            change(`"sprintCount":20`, `"sprintCount":0`),
		"wrong type":           change(`"furigana":false`, `"furigana":"no"`),
		"snake_case key":       change(`"sprintCount"`, `"sprint_count"`),
		"bad audio plays":      change(`"audioPlays":3`, `"audioPlays":0`),
		"exam count too big":   change(`"reading":0`, `"reading":11`),
		"exam order short":     change(`"listening","reading","grammar","vocabulary"`, `"listening","reading","grammar"`),
		"exam order long":      change(`"grammar","vocabulary"`, `"grammar","vocabulary","grammar"`),
		"exam order duplicate": change(`"listening","reading"`, `"listening","listening"`),
		"exam all zero":        change(`"vocabulary":5,"grammar":6,"reading":0,"listening":2`, `"vocabulary":0,"grammar":0,"reading":0,"listening":0`),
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
