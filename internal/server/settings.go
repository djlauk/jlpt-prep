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
	MiniExam    *struct {
		Order      []string `json:"order"`
		Vocabulary *int     `json:"vocabulary"`
		Grammar    *int     `json:"grammar"`
		Reading    *int     `json:"reading"`
		Listening  *int     `json:"listening"`
	} `json:"miniExam"`
	AudioPlays  *int `json:"audioPlays"`
	Conjugation *struct {
		Verbs      *conjugationKindBody `json:"verbs"`
		Adjectives *conjugationKindBody `json:"adjectives"`
		Count      *int                 `json:"count"`
		Feedback   *string              `json:"feedback"`
	} `json:"conjugation"`
}

type conjugationKindBody struct {
	Enabled *bool    `json:"enabled"`
	Levels  []string `json:"levels"`
	Forms   []string `json:"forms"`
}

func (k *conjugationKindBody) complete() bool {
	return k != nil && k.Enabled != nil && k.Levels != nil && k.Forms != nil
}

func (k *conjugationKindBody) kind() settings.ConjugationKind {
	return settings.ConjugationKind{Enabled: *k.Enabled, Levels: k.Levels, Forms: k.Forms}
}

func (b settingsBody) settings() (settings.Settings, error) {
	m, c := b.MiniExam, b.Conjugation
	if b.Language == nil || b.Theme == nil || b.Furigana == nil || b.SprintCount == nil || b.StatsWindow == nil ||
		m == nil || m.Order == nil || m.Vocabulary == nil || m.Grammar == nil || m.Reading == nil || m.Listening == nil ||
		b.AudioPlays == nil || c == nil || !c.Verbs.complete() || !c.Adjectives.complete() ||
		c.Count == nil || c.Feedback == nil {
		return settings.Settings{}, errors.New("all fields are required: language, theme, furigana, sprintCount, statsWindow, " +
			"miniExam (order, vocabulary, grammar, reading, listening), audioPlays, " +
			"conjugation (verbs and adjectives (enabled, levels, forms), count, feedback)")
	}
	var order [4]string
	if len(m.Order) != len(order) {
		return settings.Settings{}, fmt.Errorf("miniExam.order must have %d sections, got %d", len(order), len(m.Order))
	}
	copy(order[:], m.Order)
	s := settings.Settings{
		Language: *b.Language, Theme: *b.Theme, Furigana: *b.Furigana, SprintCount: *b.SprintCount, StatsWindow: *b.StatsWindow,
		MiniExam: settings.MiniExam{
			Order: order, Vocabulary: *m.Vocabulary, Grammar: *m.Grammar, Reading: *m.Reading, Listening: *m.Listening,
		},
		AudioPlays: *b.AudioPlays,
		Conjugation: settings.Conjugation{Verbs: c.Verbs.kind(), Adjectives: c.Adjectives.kind(),
			Count: *c.Count, Feedback: *c.Feedback},
	}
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
