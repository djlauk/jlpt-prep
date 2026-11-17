package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/djlauk/jlpt-prep/internal/editor"
)

// maxImportBody is the largest import upload, with room for the envelope.
const maxImportBody = editor.MaxImportSize + 1<<20

// handleExport sends the chosen sets (?set=a.yaml&set=b.yaml) as a ZIP
// with their media, or with format=yaml one set file as it is.
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	sets := r.URL.Query()["set"]
	if r.URL.Query().Get("format") == "yaml" {
		if len(sets) != 1 {
			writeJSON(w, http.StatusBadRequest, apiError{Error: "a YAML export takes exactly one set", Code: "bad-request"})
			return
		}
		data, err := s.editor.SetFile(sets[0])
		if err != nil {
			s.adminError(w, err)
			return
		}
		sendFile(w, sets[0], "application/yaml", data)
		return
	}
	var buf bytes.Buffer
	if err := s.editor.Export(&buf, sets); err != nil {
		s.adminError(w, err)
		return
	}
	name := "jlpt-sets-" + time.Now().Format("20060102") + ".zip"
	if len(sets) == 1 {
		name = strings.TrimSuffix(strings.TrimSuffix(sets[0], ".yaml"), ".yml") + ".zip"
	}
	sendFile(w, name, "application/zip", buf.Bytes())
}

func sendFile(w http.ResponseWriter, name, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// handleImportPreview takes multipart/form-data with a "file" part (ZIP or
// set file) and returns what an import would do. Nothing is written.
func (s *Server) handleImportPreview(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBody)
	mr, err := r.MultipartReader()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "body must be multipart/form-data", Code: "bad-request"})
		return
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, apiError{Error: "missing file", Code: "bad-request"})
			return
		}
		if err != nil {
			s.uploadReadError(w, err)
			return
		}
		if part.FormName() != "file" {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(part, editor.MaxImportSize+1))
		if err != nil {
			s.uploadReadError(w, err)
			return
		}
		if len(data) > editor.MaxImportSize {
			s.adminError(w, &editor.TooLargeError{Limit: editor.MaxImportSize})
			return
		}
		p, err := s.editor.PreviewImport(part.FileName(), data)
		if err != nil {
			s.adminError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, p)
		return
	}
}

// importApplyBody is the body of POST /api/admin/import/{token}.
type importApplyBody struct {
	// ValidOnly confirms importing without the skipped items.
	ValidOnly bool `json:"validOnly"`
	// Media holds a choice per media conflict.
	Media map[string]editor.MediaChoice `json:"media"`
}

func (s *Server) handleImportApply(w http.ResponseWriter, r *http.Request) {
	body, ok := jsonBody(w, r)
	if !ok {
		return
	}
	var req importApplyBody
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: `body must be {"validOnly": bool, "media": {"<file>": "keep-both" | "replace" | "skip"}}`, Code: "bad-request"})
		return
	}
	res, err := s.editor.ApplyImport(r.PathValue("token"), req.ValidOnly, req.Media)
	if err != nil {
		s.adminError(w, err)
		return
	}
	s.log.Info("import applied", "files", res.Files, "media", res.Media,
		"new", res.Counts.New, "updated", res.Counts.Updated)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleImportDiscard(w http.ResponseWriter, r *http.Request) {
	s.editor.DiscardImport(r.PathValue("token"))
	w.WriteHeader(http.StatusNoContent)
}
