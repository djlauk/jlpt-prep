package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/djlauk/jlpt-prep/internal/editor"
)

func importFile(f adminFixture, filename string, data []byte, headers ...string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", filename)
	_, _ = fw.Write(data)
	_ = mw.Close()
	rec := httptest.NewRecorder()
	req := newRequest(http.MethodPost, "/api/admin/import", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	f.srv.Handler().ServeHTTP(rec, req)
	return rec
}

func preview(t *testing.T, f adminFixture, filename string, data []byte) editor.ImportPreview {
	t.Helper()
	rec := importFile(f, filename, data)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview = %d %s", rec.Code, rec.Body)
	}
	var p editor.ImportPreview
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAdminExport(t *testing.T) {
	f := newAdminFixture(t)
	rec := f.send(http.MethodGet, "/api/admin/export?set=test.yaml", "", "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/zip" ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), `filename=test.zip`) {
		t.Fatalf("export = %d %v", rec.Code, rec.Header())
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range zr.File {
		names = append(names, e.Name)
	}
	if strings.Join(names, " ") != "sets/test.yaml media/a.mp3" {
		t.Fatalf("entries = %v", names)
	}

	rec = f.send(http.MethodGet, "/api/admin/export?set=test.yaml&format=yaml", "", "")
	if rec.Code != http.StatusOK || rec.Body.String() != testSet {
		t.Fatalf("yaml export = %d", rec.Code)
	}
	for target, want := range map[string]int{
		"/api/admin/export":                                      http.StatusBadRequest,
		"/api/admin/export?set=nope.yaml":                        http.StatusNotFound,
		"/api/admin/export?set=..%2Ftest.yaml":                   http.StatusBadRequest,
		"/api/admin/export?set=test.yaml&set=x.yaml&format=yaml": http.StatusBadRequest,
	} {
		if rec := f.send(http.MethodGet, target, "", ""); rec.Code != want {
			t.Errorf("%s = %d, want %d", target, rec.Code, want)
		}
	}
}

func TestAdminImportRoundTrip(t *testing.T) {
	f := newAdminFixture(t)
	zipData := f.send(http.MethodGet, "/api/admin/export?set=test.yaml", "", "").Body.Bytes()
	for _, p := range []string{"sets/test.yaml", "media/a.mp3"} {
		if err := os.Remove(filepath.Join(f.data, filepath.FromSlash(p))); err != nil {
			t.Fatal(err)
		}
	}
	p := preview(t, f, "test.zip", zipData)
	if p.Token == "" || p.Counts.New != 3 || p.Counts.Skipped != 0 {
		t.Fatalf("preview = %+v", p)
	}
	rec := f.send(http.MethodPost, "/api/admin/import/"+p.Token, "", `{"validOnly": false, "media": {}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("apply = %d %s", rec.Code, rec.Body)
	}
	data, err := os.ReadFile(filepath.Join(f.data, "sets", "test.yaml"))
	if err != nil || string(data) != testSet {
		t.Fatalf("imported file differs: %v", err)
	}
	if rec := f.do(http.MethodGet, "/api/sets/test.yaml"); !strings.Contains(rec.Body.String(), "q-l2") {
		t.Fatalf("library not reloaded: %s", rec.Body)
	}
}

func TestAdminImportErrors(t *testing.T) {
	f := newAdminFixture(t)
	set := []byte(testSet)
	if rec := importFile(f, "x.yaml", set, "Sec-Fetch-Site", "cross-site"); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site import = %d", rec.Code)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("../evil.yaml")
	_, _ = w.Write(set)
	_ = zw.Close()
	if rec := importFile(f, "evil.zip", buf.Bytes()); rec.Code != http.StatusBadRequest || errorCode(t, rec).Code != "bad-request" {
		t.Fatalf("unsafe zip = %d %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(filepath.Join(f.data, "evil.yaml")); !os.IsNotExist(err) {
		t.Fatal("unsafe entry written")
	}

	if rec := f.send(http.MethodPost, "/api/admin/import/nope", "", `{}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown token = %d", rec.Code)
	}

	p := preview(t, f, "test.yaml", set)
	if rec := f.send(http.MethodPost, "/api/admin/import/"+p.Token, "", `{"bogus": 1}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field = %d", rec.Code)
	}
	if err := os.WriteFile(filepath.Join(f.data, "sets", "new.yaml"), set, 0o644); err != nil {
		t.Fatal(err)
	}
	rec := f.send(http.MethodPost, "/api/admin/import/"+p.Token, "", `{}`)
	if rec.Code != http.StatusConflict || errorCode(t, rec).Code != "stale" {
		t.Fatalf("stale = %d %s", rec.Code, rec.Body)
	}

	p = preview(t, f, "test.yaml", set)
	if rec := f.send(http.MethodDelete, "/api/admin/import/"+p.Token, "", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("discard = %d", rec.Code)
	}
	if rec := f.send(http.MethodPost, "/api/admin/import/"+p.Token, "", `{}`); rec.Code != http.StatusNotFound {
		t.Fatalf("after discard = %d", rec.Code)
	}
}
