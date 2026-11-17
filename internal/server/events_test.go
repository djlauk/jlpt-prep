package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/djlauk/jlpt-prep/internal/events"
)

const eventJSON = `{"v":1,"ts":"2026-11-10T09:12:03Z","session":"sess0001","mode":"sprint","feedback":"end",` +
	`"question":"q-0001","group":null,"set":"test.yaml","section":"grammar","format":"choice",` +
	`"result":"correct","ms":1200,"chosen":[1],"order":[2,1,3]}`

func newEventsServer(t *testing.T) (*Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), events.FileName)
	return New(Options{Events: events.NewLog(path)}), path
}

func post(srv *Server, body, contentType string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodPost, "/api/events", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestEventsRoundTrip(t *testing.T) {
	srv, _ := newEventsServer(t)
	rec := post(srv, `{"events":[`+eventJSON+`,`+eventJSON+`]}`, "application/json; charset=utf-8")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"written":2`) {
		t.Fatalf("post: %d %s", rec.Code, rec.Body)
	}

	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, newRequest(http.MethodGet, "/api/events", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("get: %d", rec.Code)
	}
	var got events.ReadResult
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 2 || got.Events[0].Question != "q-0001" || got.Problems == nil {
		t.Fatalf("got %+v", got)
	}
}

func TestEventsGetEmptyAndCorrupt(t *testing.T) {
	srv, path := newEventsServer(t)
	get := func() string {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, newRequest(http.MethodGet, "/api/events", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("get: %d", rec.Code)
		}
		return rec.Body.String()
	}
	if body := get(); !strings.Contains(body, `"events":[]`) || !strings.Contains(body, `"problems":[]`) {
		t.Fatalf("empty: %s", body)
	}
	if err := os.WriteFile(path, []byte("garbage\n"+eventJSON+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var got events.ReadResult
	if err := json.Unmarshal([]byte(get()), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 1 || len(got.Problems) != 1 || got.Problems[0].Line != 1 ||
		got.Problems[0].File != "progress/events.jsonl" {
		t.Fatalf("got %+v", got)
	}
}

func TestEventsPostRejects(t *testing.T) {
	srv, path := newEventsServer(t)
	cases := []struct {
		name, body, ct string
		status         int
	}{
		{"form content type", `{"events":[` + eventJSON + `]}`, "text/plain", http.StatusUnsupportedMediaType},
		{"no content type", `{"events":[` + eventJSON + `]}`, "", http.StatusUnsupportedMediaType},
		{"invalid JSON", `{"events":[`, "application/json", http.StatusBadRequest},
		{"unknown field", `{"events":[],"x":1}`, "application/json", http.StatusBadRequest},
		{"empty batch", `{"events":[]}`, "application/json", http.StatusBadRequest},
		{"invalid event", `{"events":[` + strings.Replace(eventJSON, `"correct"`, `"maybe"`, 1) + `]}`, "application/json", http.StatusBadRequest},
		{"too large", `{"events":[` + strings.Repeat(" ", 2<<20) + `]}`, "application/json", http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if rec := post(srv, c.body, c.ct); rec.Code != c.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, c.status, rec.Body)
			}
		})
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("rejected requests wrote the file: %v", err)
	}
}

func TestProgressExportAndReset(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "progress", events.FileName)
	backups := filepath.Join(dir, "backups")
	now := time.Date(2026, 11, 17, 8, 30, 0, 0, time.UTC)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := New(Options{Events: events.NewLog(path), BackupsDir: backups, Now: func() time.Time { return now }})
	if rec := post(srv, `{"events":[`+eventJSON+`,`+eventJSON+`]}`, "application/json"); rec.Code != http.StatusOK {
		t.Fatalf("append = %d %s", rec.Code, rec.Body)
	}
	file, _ := os.ReadFile(path)

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, newRequest(http.MethodGet, "/api/progress/export", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != string(file) ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), "jlpt-progress-20261117.jsonl") {
		t.Fatalf("export = %d %v", rec.Code, rec.Header())
	}

	reset := func(body string, headers ...string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := newRequest(http.MethodPost, "/api/progress/reset", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for i := 0; i+1 < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		srv.Handler().ServeHTTP(rec, req)
		return rec
	}
	if rec := reset(`{}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("reset without confirm = %d", rec.Code)
	}
	if rec := reset(`{"confirm":true}`, "Sec-Fetch-Site", "cross-site"); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site reset = %d", rec.Code)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("events file gone before a confirmed reset")
	}
	rec = reset(`{"confirm":true}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "20261117-083000-events.jsonl") {
		t.Fatalf("reset = %d %s", rec.Code, rec.Body)
	}
	backup, err := os.ReadFile(filepath.Join(backups, "20261117-083000-events.jsonl"))
	if err != nil || string(backup) != string(file) {
		t.Fatalf("backup differs: %v", err)
	}
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, newRequest(http.MethodGet, "/api/events", nil))
	var res events.ReadResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || len(res.Events) != 0 {
		t.Fatalf("events after reset: %s", rec.Body)
	}
}
