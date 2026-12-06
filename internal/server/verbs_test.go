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

const testVerbs = `schema: 1
title: "Verbs"
level: N5
default_language: en
verbs:
  - id: verb-taberu
    verb: 食[た]べる
    class: ichidan
    meaning: { en: "to eat" }
`

func TestVerbsEndpointAndReload(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"sets", "media", "verbs", "adjectives"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(dir, "sets", "test.yaml"), testSet)
	write(t, filepath.Join(dir, "media", "a.mp3"), "ID3")
	write(t, filepath.Join(dir, "verbs", "n5.yaml"), testVerbs)
	srv := New(Options{
		Content:  content.NewStore(filepath.Join(dir, "sets"), filepath.Join(dir, "media")),
		Words:    content.NewWordStore(filepath.Join(dir, "verbs"), filepath.Join(dir, "adjectives")),
		MediaDir: filepath.Join(dir, "media"),
	})
	do := func(method, target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, newRequest(method, target, nil))
		return rec
	}

	rec := do(http.MethodGet, "/api/verbs")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		Lists []struct {
			ID    string `json:"id"`
			Verbs []struct {
				ID      string            `json:"id"`
				Verb    string            `json:"verb"`
				Class   string            `json:"class"`
				Level   string            `json:"level"`
				Meaning map[string]string `json:"meaning"`
			} `json:"verbs"`
		} `json:"lists"`
		Problems []content.Problem `json:"problems"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Lists) != 1 || len(got.Lists[0].Verbs) != 1 {
		t.Fatalf("lists: %+v", got.Lists)
	}
	v := got.Lists[0].Verbs[0]
	if v.Verb != "食[た]べる" || v.Class != "ichidan" || v.Level != "N5" || v.Meaning["en"] != "to eat" {
		t.Fatalf("verb: %+v", v)
	}

	// A broken list shows after reload, among the set problems.
	write(t, filepath.Join(dir, "verbs", "broken.yaml"), "schema: 1\n")
	rec = do(http.MethodPost, "/api/reload")
	if rec.Code != http.StatusOK {
		t.Fatalf("reload status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"file":"verbs/broken.yaml"`) {
		t.Fatalf("reload lacks the verb problem: %s", rec.Body)
	}
	if !strings.Contains(do(http.MethodGet, "/api/sets").Body.String(), `"file":"verbs/broken.yaml"`) {
		t.Fatal("set list lacks the verb problem")
	}

	// Adjectives: picked up by reload, problems among the set problems.
	if body := do(http.MethodGet, "/api/adjectives").Body.String(); !strings.Contains(body, `"lists":[]`) {
		t.Fatalf("adjectives before: %s", body)
	}
	write(t, filepath.Join(dir, "adjectives", "n5.yaml"), testAdjectives)
	write(t, filepath.Join(dir, "adjectives", "broken.yaml"), "schema: 1\n")
	if body := do(http.MethodPost, "/api/reload").Body.String(); !strings.Contains(body, `"file":"adjectives/broken.yaml"`) {
		t.Fatalf("reload lacks the adjective problem: %s", body)
	}
	var adj struct {
		Lists []struct {
			Adjectives []struct {
				Adjective string `json:"adjective"`
				Class     string `json:"class"`
			} `json:"adjectives"`
		} `json:"lists"`
	}
	if err := json.Unmarshal(do(http.MethodGet, "/api/adjectives").Body.Bytes(), &adj); err != nil {
		t.Fatal(err)
	}
	if len(adj.Lists) != 1 || len(adj.Lists[0].Adjectives) != 1 || adj.Lists[0].Adjectives[0].Adjective != "高[たか]い" {
		t.Fatalf("adjectives: %+v", adj)
	}
}

const testAdjectives = `schema: 1
title: "Adjectives"
level: N5
default_language: en
adjectives:
  - id: adj-takai
    adjective: 高[たか]い
    class: i
    meaning: { en: "high, expensive" }
`
