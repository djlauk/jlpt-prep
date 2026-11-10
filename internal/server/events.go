package server

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"

	"github.com/djlauk/jlpt-prep/internal/events"
)

// maxEventsBody limits POST /api/events. A full batch of MaxBatch events
// is far below it.
const maxEventsBody = 1 << 20

// AppendRequest is the body of POST /api/events.
type AppendRequest struct {
	Events []events.Event `json:"events"`
}

func (s *Server) handleEvents(w http.ResponseWriter, _ *http.Request) {
	res, err := s.events.Read()
	if err != nil {
		s.log.Error("read events", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "events file unreadable"})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// handleAppendEvents requires a JSON content type. Browsers send that type
// cross-site only after a CORS preflight, which this server never allows,
// so other websites cannot post plain forms here.
func (s *Server) handleAppendEvents(w http.ResponseWriter, r *http.Request) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "content type must be application/json"})
		return
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxEventsBody))
	dec.DisallowUnknownFields()
	var req AppendRequest
	if err := dec.Decode(&req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request too large"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON: " + err.Error()})
		return
	}
	err := s.events.Append(req.Events)
	var batchErr *events.BatchError
	switch {
	case errors.As(err, &batchErr), errors.Is(err, events.ErrBatchSize):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case err != nil:
		s.log.Error("append events", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "events not saved"})
	default:
		writeJSON(w, http.StatusOK, map[string]int{"written": len(req.Events)})
	}
}
