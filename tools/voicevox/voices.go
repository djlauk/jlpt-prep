package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// pauses are silences in seconds.
type pauses struct {
	Speakers float64 `yaml:"speakers"` // between dialogue speakers
	Narrator float64 `yaml:"narrator"` // before and after the narrator
	End      float64 `yaml:"end"`      // after the last line
}

// voicesFile is voices.yaml in the data directory.
type voicesFile struct {
	// Speakers maps transcript labels (女, 男の人, …) and "narrator" to a
	// VOICEVOX character, "Name" or "Name/Style".
	Speakers map[string]string `yaml:"speakers"`
	Speed    float64           `yaml:"speed"`
	Pauses   pauses            `yaml:"pauses"`
	// Chime lists the notes played before the first line, e.g. [D5, B4].
	// An empty list turns the chime off.
	Chime []string `yaml:"chime"`
	// RisingQuestions reads sentences ending in か。 as questions (rising
	// pitch).
	RisingQuestions bool `yaml:"rising_questions"`

	chimeFreqs []float64
}

var (
	defaultPauses = pauses{Speakers: 0.5, Narrator: 1.2, End: 2}
	defaultChime  = []string{"D5", "B4"}
)

func loadVoices(path string) (voicesFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return voicesFile{}, fmt.Errorf("read voices file: %w (start from tools/voicevox/voices.example.yaml)", err)
	}
	v := voicesFile{Speed: 1, Pauses: defaultPauses, Chime: defaultChime, RisingQuestions: true}
	if err := yaml.Unmarshal(data, &v); err != nil {
		return voicesFile{}, fmt.Errorf("%s: %w", path, err)
	}
	for _, n := range v.Chime {
		f, err := noteFreq(n)
		if err != nil {
			return voicesFile{}, fmt.Errorf("%s: chime: %w", path, err)
		}
		v.chimeFreqs = append(v.chimeFreqs, f)
	}
	if v.Speakers[narrator] == "" {
		return voicesFile{}, fmt.Errorf("%s: speakers needs a %q entry", path, narrator)
	}
	if v.Speed <= 0 {
		return voicesFile{}, fmt.Errorf("%s: speed must be positive", path)
	}
	for _, p := range []float64{v.Pauses.Speakers, v.Pauses.Narrator, v.Pauses.End} {
		if p < 0 || p > 60 {
			return voicesFile{}, fmt.Errorf("%s: pauses must be between 0 and 60 seconds", path)
		}
	}
	return v, nil
}

// labels returns the speaker labels as a set.
func (v voicesFile) labels() map[string]bool {
	m := make(map[string]bool, len(v.Speakers))
	for k := range v.Speakers {
		m[k] = true
	}
	return m
}

// engineSpeaker is one entry of the engine's GET /speakers.
type engineSpeaker struct {
	Name   string `json:"name"`
	Styles []struct {
		Name string `json:"name"`
		ID   int    `json:"id"`
	} `json:"styles"`
}

// voice is a resolved VOICEVOX style.
type voice struct {
	Name  string // character name, used in the credit
	Style string
	ID    int
}

// resolveVoice finds "Name" (first style) or "Name/Style" among the engine's
// speakers.
func resolveVoice(spec string, speakers []engineSpeaker) (voice, error) {
	name, style, _ := strings.Cut(spec, "/")
	name, style = strings.TrimSpace(name), strings.TrimSpace(style)
	for _, s := range speakers {
		if s.Name != name {
			continue
		}
		if len(s.Styles) == 0 {
			return voice{}, fmt.Errorf("voice %q has no styles", name)
		}
		if style == "" {
			return voice{name, s.Styles[0].Name, s.Styles[0].ID}, nil
		}
		var have []string
		for _, st := range s.Styles {
			if st.Name == style {
				return voice{name, st.Name, st.ID}, nil
			}
			have = append(have, st.Name)
		}
		return voice{}, fmt.Errorf("voice %q has no style %q (styles: %s)", name, style, strings.Join(have, ", "))
	}
	return voice{}, fmt.Errorf("voice %q is not installed in VOICEVOX", name)
}
