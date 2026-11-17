package server

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/djlauk/jlpt-prep/internal/content"
	"github.com/djlauk/jlpt-prep/internal/editor"
)

type adminFixture struct {
	contentFixture
	data string
}

func newAdminFixture(t *testing.T) adminFixture {
	t.Helper()
	f := newContentFixture(t)
	data := filepath.Join(f.dir, "data")
	if err := os.Remove(filepath.Join(data, "sets", "broken.yaml")); err != nil {
		t.Fatal(err)
	}
	store := content.NewStore(filepath.Join(data, "sets"), filepath.Join(data, "media"))
	ed := editor.New(editor.Options{SetsDir: filepath.Join(data, "sets"), MediaDir: filepath.Join(data, "media"),
		BackupsDir: filepath.Join(data, "backups"), Store: store})
	f.srv = New(Options{Content: store, MediaDir: filepath.Join(data, "media"), Editor: ed})
	return adminFixture{contentFixture: f, data: data}
}

func (f adminFixture) send(method, target, rev, body string, headers ...string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := newRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if rev != "" {
		req.Header.Set("If-Match", `"`+rev+`"`)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	f.srv.Handler().ServeHTTP(rec, req)
	return rec
}

func (f adminFixture) set(t *testing.T, name string) editor.RawSet {
	t.Helper()
	rec := f.send(http.MethodGet, "/api/admin/sets/"+name, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET set = %d %s", rec.Code, rec.Body)
	}
	var rs editor.RawSet
	if err := json.Unmarshal(rec.Body.Bytes(), &rs); err != nil {
		t.Fatal(err)
	}
	return rs
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) apiError {
	t.Helper()
	var e apiError
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	return e
}

func TestAdminGetSet(t *testing.T) {
	f := newAdminFixture(t)
	rs := f.set(t, "test.yaml")
	if rs.ID != "test.yaml" || rs.Revision == "" || len(rs.Questions) != 1 || len(rs.Groups) != 1 {
		t.Fatalf("set = %+v", rs)
	}
	if rec := f.send(http.MethodGet, "/api/admin/sets/nope.yaml", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("missing set = %d", rec.Code)
	}
	for _, target := range []string{"/api/admin/sets/..%2Fsecret.yaml", "/api/admin/sets/x.txt", "/api/admin/sets/%2e%2e"} {
		if rec := f.send(http.MethodGet, target, "", ""); rec.Code != http.StatusBadRequest && rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 400 or 404", target, rec.Code)
		}
	}
}

func TestAdminItemLifecycle(t *testing.T) {
	f := newAdminFixture(t)
	rev := f.set(t, "test.yaml").Revision

	// Create.
	rec := f.send(http.MethodPost, "/api/admin/sets/test.yaml/questions", rev,
		`{"section":"vocabulary","prompt":"新[あたら]しい","options":["a","b","c"],"answer":2}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rec.Code, rec.Body)
	}
	var res writeResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || !content.ValidID(res.ID) {
		t.Fatalf("result = %s", rec.Body)
	}
	// The public API sees it after the automatic reload.
	if rec := f.do(http.MethodGet, "/api/sets/test.yaml"); !strings.Contains(rec.Body.String(), res.ID) {
		t.Fatalf("new question not in /api/sets: %s", rec.Body)
	}

	// Change with a stale revision: 409 revision.
	rec = f.send(http.MethodPut, "/api/admin/sets/test.yaml/items/"+res.ID, rev, `{"section":"vocabulary","prompt":"x","options":["a","b","c"],"answer":1}`)
	if rec.Code != http.StatusConflict || errorCode(t, rec).Code != "revision" {
		t.Fatalf("stale PUT = %d %s", rec.Code, rec.Body)
	}
	// Invalid change: 422 with problems.
	rev = res.Set.Revision
	rec = f.send(http.MethodPut, "/api/admin/sets/test.yaml/items/"+res.ID, rev, `{"section":"vocabulary","prompt":"x","options":["a","b","c"],"answer":5}`)
	if e := errorCode(t, rec); rec.Code != http.StatusUnprocessableEntity || e.Code != "invalid" || len(e.Problems) == 0 {
		t.Fatalf("invalid PUT = %d %s", rec.Code, rec.Body)
	}
	// Valid change.
	rec = f.send(http.MethodPut, "/api/admin/sets/test.yaml/items/"+res.ID, rev, `{"section":"vocabulary","prompt":"changed","options":["a","b","c"],"answer":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT = %d %s", rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	// Delete.
	rec = f.send(http.MethodDelete, "/api/admin/sets/test.yaml/items/"+res.Set.Questions[1].ID, res.Set.Revision, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE = %d %s", rec.Code, rec.Body)
	}
	if rec := f.do(http.MethodGet, "/api/sets/test.yaml"); strings.Contains(rec.Body.String(), "changed") {
		t.Fatal("deleted question still served")
	}
}

func TestAdminWritesNeedRevisionAndJSON(t *testing.T) {
	f := newAdminFixture(t)
	if rec := f.send(http.MethodDelete, "/api/admin/sets/test.yaml/items/q-grammar", "", ""); rec.Code != http.StatusPreconditionRequired {
		t.Fatalf("no If-Match = %d", rec.Code)
	}
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodPut, "/api/admin/sets/test.yaml", strings.NewReader(`{"title":"x"}`))
	req.Header.Set("If-Match", f.set(t, "test.yaml").Revision)
	req.Header.Set("Content-Type", "text/plain")
	f.srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain = %d", rec.Code)
	}
}

func TestAdminSetLifecycle(t *testing.T) {
	f := newAdminFixture(t)
	rec := f.send(http.MethodPost, "/api/admin/sets", "", `{"name":"week-3.yaml","header":{"title":"Week 3","level":"N4","default_language":"en"}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rec.Code, rec.Body)
	}
	if rec := f.send(http.MethodPost, "/api/admin/sets", "", `{"name":"week-3.yaml","header":{"title":"Again","level":"N4","default_language":"en"}}`); errorCode(t, rec).Code != "exists" {
		t.Fatalf("duplicate = %d %s", rec.Code, rec.Body)
	}
	if rec := f.send(http.MethodPost, "/api/admin/sets", "", `{"name":"../x.yaml","header":{}}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad name = %d", rec.Code)
	}
	rev := f.set(t, "week-3.yaml").Revision
	rec = f.send(http.MethodPut, "/api/admin/sets/week-3.yaml", rev, `{"title":"Woche 3","level":"N4","default_language":"de"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("header = %d %s", rec.Code, rec.Body)
	}
	rev = f.set(t, "week-3.yaml").Revision
	rec = f.send(http.MethodDelete, "/api/admin/sets/week-3.yaml", rev, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "-deleted-week-3.yaml") {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	entries, _ := os.ReadDir(filepath.Join(f.data, "backups"))
	if len(entries) != 1 {
		t.Fatalf("backups = %v", entries)
	}
}

func TestAdminGroupQuestionRoute(t *testing.T) {
	f := newAdminFixture(t)
	rec := f.send(http.MethodPost, "/api/admin/sets/test.yaml/groups/g-listen/questions", f.set(t, "test.yaml").Revision,
		`{"options":["A","B","C"],"answer":3}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add to group = %d %s", rec.Code, rec.Body)
	}
	if rs := f.set(t, "test.yaml"); len(rs.Groups[0].Questions) != 3 {
		t.Fatalf("group has %d questions", len(rs.Groups[0].Questions))
	}
}

func upload(f adminFixture, name, onConflict string, data []byte, headers ...string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("name", name)
	if onConflict != "" {
		_ = mw.WriteField("onConflict", onConflict)
	}
	fw, _ := mw.CreateFormFile("file", "original-name.bin")
	_, _ = fw.Write(data)
	_ = mw.Close()
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodPost, "/api/admin/media", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	f.srv.Handler().ServeHTTP(rec, req)
	return rec
}

var testPNG = []byte("\x89PNG\r\n\x1a\nxxxx")

func TestAdminMedia(t *testing.T) {
	f := newAdminFixture(t)
	if rec := upload(f, "park.png", "", testPNG); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"park.png"`) {
		t.Fatalf("upload = %d %s", rec.Code, rec.Body)
	}
	rec := upload(f, "park.png", "", append(append([]byte{}, testPNG...), 'y'))
	if e := errorCode(t, rec); rec.Code != http.StatusConflict || e.Code != "media-exists" || e.Suggestion != "park-2.png" {
		t.Fatalf("conflict = %d %s", rec.Code, rec.Body)
	}
	if rec := upload(f, "../../evil.png", "", testPNG); rec.Code != http.StatusBadRequest {
		t.Fatalf("malicious name = %d", rec.Code)
	}
	if rec := upload(f, "fake.png", "", []byte("MZ executable")); rec.Code != http.StatusBadRequest {
		t.Fatalf("wrong content = %d", rec.Code)
	}

	rec = f.send(http.MethodGet, "/api/admin/media", "", "")
	var list editor.MediaList
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	used := map[string]int{}
	for _, m := range list.Files {
		used[m.Name] = len(m.UsedBy)
	}
	if used["a.mp3"] != 1 || used["park.png"] != 0 {
		t.Fatalf("media = %+v", list.Files)
	}

	if rec := f.send(http.MethodDelete, "/api/admin/media/a.mp3", "", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("delete used = %d", rec.Code)
	}
	if rec := f.send(http.MethodDelete, "/api/admin/media/park.png", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("delete orphan = %d %s", rec.Code, rec.Body)
	}
	if rec := f.send(http.MethodDelete, "/api/admin/media/..%2Fsecret.png", "", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("delete traversal = %d", rec.Code)
	}
	if _, err := os.Stat(filepath.Join(f.data, "secret.png")); err != nil {
		t.Fatal("file outside media/ was touched")
	}
}

func TestAdminCrossSiteRejected(t *testing.T) {
	f := newAdminFixture(t)
	if rec := upload(f, "x.png", "", testPNG, "Sec-Fetch-Site", "cross-site"); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site upload = %d", rec.Code)
	}
	rev := f.set(t, "test.yaml").Revision
	if rec := f.send(http.MethodDelete, "/api/admin/sets/test.yaml", rev, "", "Sec-Fetch-Site", "cross-site"); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site delete = %d", rec.Code)
	}
	if _, err := os.Stat(filepath.Join(f.data, "sets", "test.yaml")); err != nil {
		t.Fatal("set deleted by cross-site request")
	}
}
