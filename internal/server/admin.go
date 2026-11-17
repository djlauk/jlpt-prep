package server

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/djlauk/jlpt-prep/internal/content"
	"github.com/djlauk/jlpt-prep/internal/editor"
)

// Admin API (server mode only). Docs: docs/developers.md, "Admin API".

const (
	maxAdminBody  = 1 << 20
	maxFieldValue = 1 << 10
	// The multipart envelope adds a little to the largest allowed file.
	maxUploadBody = editor.MaxAudioSize + 1<<20
)

func (s *Server) routeAdmin() {
	s.mux.HandleFunc("GET /api/admin/sets/{set}", s.handleAdminSet)
	s.mux.HandleFunc("POST /api/admin/sets", s.handleCreateSet)
	s.mux.HandleFunc("PUT /api/admin/sets/{set}", s.handleUpdateHeader)
	s.mux.HandleFunc("DELETE /api/admin/sets/{set}", s.handleDeleteSet)
	s.mux.HandleFunc("POST /api/admin/sets/{set}/questions", s.handleAddQuestion)
	s.mux.HandleFunc("POST /api/admin/sets/{set}/groups", s.handleAddGroup)
	s.mux.HandleFunc("POST /api/admin/sets/{set}/groups/{group}/questions", s.handleAddQuestion)
	s.mux.HandleFunc("PUT /api/admin/sets/{set}/items/{id}", s.handleUpdateItem)
	s.mux.HandleFunc("DELETE /api/admin/sets/{set}/items/{id}", s.handleDeleteItem)
	s.mux.HandleFunc("GET /api/admin/media", s.handleMediaList)
	s.mux.HandleFunc("POST /api/admin/media", s.handleUpload)
	s.mux.HandleFunc("DELETE /api/admin/media/{name}", s.handleDeleteMedia)
	s.mux.HandleFunc("GET /api/admin/export", s.handleExport)
	s.mux.HandleFunc("POST /api/admin/import", s.handleImportPreview)
	s.mux.HandleFunc("POST /api/admin/import/{token}", s.handleImportApply)
	s.mux.HandleFunc("DELETE /api/admin/import/{token}", s.handleImportDiscard)
}

// apiError is the body of every admin error. Code lets the UI react.
type apiError struct {
	Error string `json:"error"`
	Code  string `json:"code"`
	// Problems for code "invalid".
	Problems []content.Problem `json:"problems,omitempty"`
	// Suggestion for code "media-exists": a free file name.
	Suggestion string `json:"suggestion,omitempty"`
}

func (s *Server) adminError(w http.ResponseWriter, err error) {
	var (
		bad      *editor.BadRequestError
		readOnly *editor.ReadOnlyError
		invalid  *editor.ValidationError
		media    *editor.MediaConflictError
		tooLarge *editor.TooLargeError
	)
	switch {
	case errors.As(err, &bad):
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error(), Code: "bad-request"})
	case errors.Is(err, editor.ErrNotFound):
		writeJSON(w, http.StatusNotFound, apiError{Error: "not found", Code: "not-found"})
	case errors.Is(err, editor.ErrExists):
		writeJSON(w, http.StatusConflict, apiError{Error: "a set with this file name exists", Code: "exists"})
	case errors.Is(err, editor.ErrStale):
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error(), Code: "stale"})
	case errors.Is(err, editor.ErrConflict):
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error(), Code: "revision"})
	case errors.As(err, &readOnly):
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error(), Code: "read-only"})
	case errors.As(err, &invalid):
		writeJSON(w, http.StatusUnprocessableEntity, apiError{Error: "the change has problems", Code: "invalid", Problems: invalid.Problems})
	case errors.As(err, &media):
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error(), Code: "media-exists", Suggestion: media.Suggestion})
	case errors.As(err, &tooLarge):
		writeJSON(w, http.StatusRequestEntityTooLarge, apiError{Error: err.Error(), Code: "too-large"})
	default:
		s.log.Error("admin", "err", err)
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "not saved: " + err.Error(), Code: "internal"})
	}
}

// revision returns the If-Match revision. Writes to existing files must
// send it, so a stale form never overwrites a newer file.
func revisionOf(w http.ResponseWriter, r *http.Request) (string, bool) {
	rev := strings.Trim(r.Header.Get("If-Match"), `" `)
	if rev == "" {
		writeJSON(w, http.StatusPreconditionRequired, apiError{Error: "If-Match header with the file revision is required", Code: "revision-required"})
		return "", false
	}
	return rev, true
}

// jsonBody reads a JSON request body (raw: the editor keeps key order).
func jsonBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, apiError{Error: "content type must be application/json", Code: "bad-request"})
		return nil, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAdminBody))
	if err != nil {
		writeJSON(w, http.StatusRequestEntityTooLarge, apiError{Error: "request too large", Code: "too-large"})
		return nil, false
	}
	return body, true
}

// writeResult is the response of item and set writes.
type writeResult struct {
	Set *editor.RawSet `json:"set"`
	// ID of a created item.
	ID string `json:"id,omitempty"`
}

func (s *Server) handleAdminSet(w http.ResponseWriter, r *http.Request) {
	rs, err := s.editor.Set(r.PathValue("set"))
	if err != nil {
		s.adminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rs)
}

// createSetBody is the body of POST /api/admin/sets.
type createSetBody struct {
	Name   string          `json:"name"`
	Header json.RawMessage `json:"header"`
}

func (s *Server) handleCreateSet(w http.ResponseWriter, r *http.Request) {
	body, ok := jsonBody(w, r)
	if !ok {
		return
	}
	var req createSetBody
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Header == nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "body must be {\"name\": ..., \"header\": {...}}", Code: "bad-request"})
		return
	}
	rs, err := s.editor.CreateSet(req.Name, req.Header)
	if err != nil {
		s.adminError(w, err)
		return
	}
	s.log.Info("set created", "set", req.Name)
	writeJSON(w, http.StatusCreated, writeResult{Set: rs})
}

func (s *Server) handleUpdateHeader(w http.ResponseWriter, r *http.Request) {
	rev, ok := revisionOf(w, r)
	if !ok {
		return
	}
	body, ok := jsonBody(w, r)
	if !ok {
		return
	}
	rs, err := s.editor.UpdateHeader(r.PathValue("set"), rev, body)
	if err != nil {
		s.adminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeResult{Set: rs})
}

func (s *Server) handleDeleteSet(w http.ResponseWriter, r *http.Request) {
	rev, ok := revisionOf(w, r)
	if !ok {
		return
	}
	name := r.PathValue("set")
	backup, err := s.editor.DeleteSet(name, rev)
	if err != nil {
		s.adminError(w, err)
		return
	}
	s.log.Info("set moved to backups", "set", name, "backup", backup)
	writeJSON(w, http.StatusOK, map[string]string{"backup": backup})
}

func (s *Server) handleAddQuestion(w http.ResponseWriter, r *http.Request) {
	rev, ok := revisionOf(w, r)
	if !ok {
		return
	}
	body, ok := jsonBody(w, r)
	if !ok {
		return
	}
	rs, id, err := s.editor.AddQuestion(r.PathValue("set"), rev, r.PathValue("group"), body)
	if err != nil {
		s.adminError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, writeResult{Set: rs, ID: id})
}

func (s *Server) handleAddGroup(w http.ResponseWriter, r *http.Request) {
	rev, ok := revisionOf(w, r)
	if !ok {
		return
	}
	body, ok := jsonBody(w, r)
	if !ok {
		return
	}
	rs, id, err := s.editor.AddGroup(r.PathValue("set"), rev, body)
	if err != nil {
		s.adminError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, writeResult{Set: rs, ID: id})
}

func (s *Server) handleUpdateItem(w http.ResponseWriter, r *http.Request) {
	rev, ok := revisionOf(w, r)
	if !ok {
		return
	}
	body, ok := jsonBody(w, r)
	if !ok {
		return
	}
	rs, err := s.editor.UpdateItem(r.PathValue("set"), rev, r.PathValue("id"), body)
	if err != nil {
		s.adminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeResult{Set: rs})
}

func (s *Server) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	rev, ok := revisionOf(w, r)
	if !ok {
		return
	}
	rs, err := s.editor.DeleteItem(r.PathValue("set"), rev, r.PathValue("id"))
	if err != nil {
		s.adminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeResult{Set: rs})
}

func (s *Server) handleMediaList(w http.ResponseWriter, _ *http.Request) {
	list, err := s.editor.Media()
	if err != nil {
		s.adminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleUpload takes multipart/form-data with the fields "name" and
// "onConflict" ("", "rename", "replace") before the "file" part.
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBody)
	mr, err := r.MultipartReader()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "body must be multipart/form-data", Code: "bad-request"})
		return
	}
	fields := map[string]string{}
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
			v, err := io.ReadAll(io.LimitReader(part, maxFieldValue))
			if err != nil {
				s.uploadReadError(w, err)
				return
			}
			fields[part.FormName()] = string(v)
			continue
		}
		name := fields["name"]
		if name == "" {
			name = part.FileName()
		}
		res, err := s.editor.Upload(name, part, editor.OnConflict(fields["onConflict"]))
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				s.uploadReadError(w, err)
				return
			}
			s.adminError(w, err)
			return
		}
		if !res.Reused {
			s.log.Info("media uploaded", "name", res.Name)
		}
		writeJSON(w, http.StatusOK, res)
		return
	}
}

func (s *Server) uploadReadError(w http.ResponseWriter, err error) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		writeJSON(w, http.StatusRequestEntityTooLarge, apiError{Error: "upload too large", Code: "too-large"})
		return
	}
	writeJSON(w, http.StatusBadRequest, apiError{Error: "invalid upload: " + err.Error(), Code: "bad-request"})
}

func (s *Server) handleDeleteMedia(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := s.editor.DeleteMedia(name); err != nil {
		s.adminError(w, err)
		return
	}
	s.log.Info("media deleted", "name", name)
	writeJSON(w, http.StatusOK, map[string]string{"deleted": name})
}
