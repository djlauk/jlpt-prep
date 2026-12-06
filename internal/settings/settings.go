// Package settings stores user preferences in settings.yaml in the data
// directory (SPEC section 5).
package settings

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/djlauk/jlpt-prep/internal/content"
	"github.com/djlauk/jlpt-prep/internal/fsutil"
)

// FileName is the settings file in the data directory.
const FileName = "settings.yaml"

// MaxFileSize limits settings.yaml. Larger files are reported as broken.
const MaxFileSize = 64 << 10

// Allowed values. Keep in sync with the frontend (i18n LOCALES, theme
// THEME_PREFERENCES, SPRINT_COUNT_MIN/MAX, STATS_WINDOW_MIN/MAX,
// MINI_EXAM_LIMITS, AUDIO_PLAYS_MIN/MAX).
var (
	Languages = []string{"en", "de"}
	Themes    = []string{"system", "light", "dark"}
)

const (
	SprintCountMin = 1
	SprintCountMax = 50
	// StatsWindow: answers per section in the main progress value.
	StatsWindowMin = 10
	StatsWindowMax = 500
)

// Settings are the user preferences.
type Settings struct {
	Language    string `json:"language"`
	Theme       string `json:"theme"`
	Furigana    bool   `json:"furigana"`
	SprintCount int    `json:"sprintCount"`
	StatsWindow int    `json:"statsWindow"`
	// MiniExam is the last used mini exam composition.
	MiniExam MiniExam `json:"miniExam"`
	// AudioPlays limits plays per audio file in exams.
	AudioPlays int `json:"audioPlays"`
	// Conjugation is the last used conjugation drill setup.
	Conjugation Conjugation `json:"conjugation"`
}

// Defaults apply for a missing file and for every missing or invalid field.
func Defaults() Settings {
	return Settings{Language: "en", Theme: "system", Furigana: true, SprintCount: 10, StatsWindow: 50,
		MiniExam: StandardMiniExam(), AudioPlays: 2, Conjugation: StandardConjugation()}
}

// Validate reports the first invalid field.
func (s Settings) Validate() error {
	if !slices.Contains(Languages, s.Language) {
		return fmt.Errorf("language must be one of %v, got %q", Languages, s.Language)
	}
	if !slices.Contains(Themes, s.Theme) {
		return fmt.Errorf("theme must be one of %v, got %q", Themes, s.Theme)
	}
	if s.SprintCount < SprintCountMin || s.SprintCount > SprintCountMax {
		return fmt.Errorf("sprint count must be %d to %d, got %d", SprintCountMin, SprintCountMax, s.SprintCount)
	}
	if s.StatsWindow < StatsWindowMin || s.StatsWindow > StatsWindowMax {
		return fmt.Errorf("stats window must be %d to %d, got %d", StatsWindowMin, StatsWindowMax, s.StatsWindow)
	}
	if err := s.MiniExam.Validate(); err != nil {
		return err
	}
	if s.AudioPlays < AudioPlaysMin || s.AudioPlays > AudioPlaysMax {
		return fmt.Errorf("audio plays must be %d to %d, got %d", AudioPlaysMin, AudioPlaysMax, s.AudioPlays)
	}
	if err := s.Conjugation.Validate(); err != nil {
		return err
	}
	return nil
}

// State is the result of reading the file.
type State struct {
	Settings Settings `json:"settings"`
	// Exists is false when there is no settings file yet.
	Exists bool `json:"exists"`
	// Problems lists what was wrong with the file. Non-empty means broken:
	// the affected fields use defaults, and Save refuses to overwrite the
	// file unless asked to.
	Problems []content.Problem `json:"problems"`
}

// ErrBroken is returned by Save when the file has problems and overwrite
// was not requested.
var ErrBroken = errors.New("settings file has problems; overwrite not confirmed")

// Store reads and writes one settings file.
type Store struct {
	path string
	mu   sync.Mutex
}

// NewStore returns a store for the file at path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Load reads the file. It never fails: problems are part of the state.
func (st *Store) Load() State {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.load()
}

func (st *Store) load() State {
	state := State{Settings: Defaults(), Problems: []content.Problem{}}
	info, err := os.Stat(st.path)
	if errors.Is(err, os.ErrNotExist) {
		return state
	}
	state.Exists = true
	if err == nil && info.Size() > MaxFileSize {
		err = fmt.Errorf("file is larger than %d KiB", MaxFileSize>>10)
	}
	var data []byte
	if err == nil {
		data, err = os.ReadFile(st.path)
	}
	if err != nil {
		state.Problems = append(state.Problems, content.Problem{File: FileName, Message: err.Error()})
		return state
	}
	state.Settings, state.Problems = Parse(data)
	return state
}

// Save writes s. If the current file has problems, it is only replaced when
// overwrite is true.
func (st *Store) Save(s Settings, overwrite bool) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if cur := st.load(); len(cur.Problems) > 0 && !overwrite {
		return cur, ErrBroken
	}
	if err := fsutil.WriteFileAtomic(st.path, Encode(s)); err != nil {
		return State{}, err
	}
	return st.load(), nil
}

// Encode renders s as settings.yaml.
func Encode(s Settings) []byte {
	return fmt.Appendf(nil, `# JLPT Trainer user preferences. Written by the app; comments are not kept.
language: %s
theme: %s
furigana: %t
sprint_count: %d
stats_window: %d
%saudio_plays: %d
%s`, s.Language, s.Theme, s.Furigana, s.SprintCount, s.StatsWindow, encodeMiniExam(s.MiniExam), s.AudioPlays,
		encodeConjugation(s.Conjugation))
}

// Parse reads settings.yaml. Missing fields use defaults silently. Invalid
// and unknown fields are problems; invalid fields use defaults.
func Parse(data []byte) (Settings, []content.Problem) {
	s := Defaults()
	problems := []content.Problem{}
	add := func(line int, format string, args ...any) {
		problems = append(problems, content.Problem{File: FileName, Line: line, Message: fmt.Sprintf(format, args...)})
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		add(0, "YAML syntax error: %v", err)
		return s, problems
	}
	if len(doc.Content) == 0 {
		return s, problems // empty file
	}
	root := doc.Content[0]
	if root.Kind == yaml.ScalarNode && root.Tag == "!!null" {
		return s, problems
	}
	if root.Kind != yaml.MappingNode {
		add(root.Line, "settings must be a mapping (key: value)")
		return s, problems
	}

	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		if seen[k.Value] {
			add(k.Line, "duplicate field %q", k.Value)
			continue
		}
		seen[k.Value] = true
		scalar := v.Kind == yaml.ScalarNode
		switch k.Value {
		case "language":
			if scalar && v.Tag == "!!str" && slices.Contains(Languages, v.Value) {
				s.Language = v.Value
			} else {
				add(v.Line, "language must be one of %v, got %q", Languages, v.Value)
			}
		case "theme":
			if scalar && v.Tag == "!!str" && slices.Contains(Themes, v.Value) {
				s.Theme = v.Value
			} else {
				add(v.Line, "theme must be one of %v, got %q", Themes, v.Value)
			}
		case "furigana":
			if scalar && v.Tag == "!!bool" {
				s.Furigana = v.Value == "true"
			} else {
				add(v.Line, "furigana must be true or false, got %q", v.Value)
			}
		case "sprint_count":
			n, err := strconv.Atoi(v.Value)
			if scalar && v.Tag == "!!int" && err == nil && n >= SprintCountMin && n <= SprintCountMax {
				s.SprintCount = n
			} else {
				add(v.Line, "sprint_count must be a whole number from %d to %d, got %q", SprintCountMin, SprintCountMax, v.Value)
			}
		case "stats_window":
			n, err := strconv.Atoi(v.Value)
			if scalar && v.Tag == "!!int" && err == nil && n >= StatsWindowMin && n <= StatsWindowMax {
				s.StatsWindow = n
			} else {
				add(v.Line, "stats_window must be a whole number from %d to %d, got %q", StatsWindowMin, StatsWindowMax, v.Value)
			}
		case "mini_exam":
			s.MiniExam = parseMiniExam(k, v, add)
		case "audio_plays":
			n, err := strconv.Atoi(v.Value)
			if scalar && v.Tag == "!!int" && err == nil && n >= AudioPlaysMin && n <= AudioPlaysMax {
				s.AudioPlays = n
			} else {
				add(v.Line, "audio_plays must be a whole number from %d to %d, got %q", AudioPlaysMin, AudioPlaysMax, v.Value)
			}
		case "conjugation":
			s.Conjugation = parseConjugation(v, add)
		default:
			add(k.Line, "unknown field %q", k.Value)
		}
	}
	return s, problems
}
