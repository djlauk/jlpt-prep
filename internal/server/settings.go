package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"

	"github.com/djlauk/jlpt-prep/internal/settings"
)

const maxSettingsBody = 16 << 10

// settingsBody is the body of PUT /api/settings. Pointers detect missing
// fields: the full object is required.
type settingsBody struct {
	Language    *string `json:"language"`
	Theme       *string `json:"theme"`
	Furigana    *bool   `json:"furigana"`
	SprintCount *int    `json:"sprintCount"`
	StatsWindow *int    `json:"statsWindow"`
}

func (b settingsBody) settings() (settings.Settings, error) {
	if b.Language == nil || b.Theme == nil || b.Furigana == nil || b.SprintCount == nil || b.StatsWindow == nil {
		return settings.Settings{}, errors.New("all fields are required: language, theme, furigana, sprintCount, statsWindow")
	}
	s := settings.Settings{Language: *b.Language, Theme: *b.Theme, Furigana: *b.Furigana, SprintCount: *b.SprintCount, StatsWindow: *b.StatsWindow}
	return s, s.Validate()
}

func (s *Server) handleSettings(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.settings.Load())
}

// handleSaveSettings writes the settings. ?overwrite=true is required to
// replace a file that has problems; without it the response is 409 with the
// current state.
func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "content type must be application/json"})
		return
	}
	overwrite := r.URL.Query().Get("overwrite") == "true"
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSettingsBody))
	dec.DisallowUnknownFields()
	var body settingsBody
	if err := dec.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON: " + err.Error()})
		return
	}
	want, err := body.settings()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	state, err := s.settings.Save(want, overwrite)
	switch {
	case errors.Is(err, settings.ErrBroken):
		writeJSON(w, http.StatusConflict, struct {
			Error string `json:"error"`
			settings.State
		}{fmt.Sprintf("%s has problems; send ?overwrite=true to replace it", settings.FileName), state})
	case err != nil:
		s.log.Error("save settings", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "settings not saved"})
	default:
		writeJSON(w, http.StatusOK, state)
	}
}
