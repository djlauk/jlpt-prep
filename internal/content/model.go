// Package content parses, validates, and loads question sets.
// The format is specified in docs/question-format.md.
package content

import (
	"bytes"
	"encoding/json"
)

// SchemaVersion is the only supported value of a set's schema field.
const SchemaVersion = 1

// Sections.
const (
	SectionListening  = "listening"
	SectionReading    = "reading"
	SectionGrammar    = "grammar"
	SectionVocabulary = "vocabulary"
)

// Sections lists all sections in display order.
var Sections = []string{SectionListening, SectionReading, SectionGrammar, SectionVocabulary}

// Levels lists all JLPT levels, easiest first.
var Levels = []string{"N5", "N4", "N3", "N2", "N1"}

// Answer formats.
const (
	FormatChoice   = "choice"
	FormatOrdering = "ordering"
)

// Set is one loaded set file. ID is the file name.
type Set struct {
	ID              string     `json:"id"`
	Schema          int        `json:"schema"`
	Title           string     `json:"title"`
	Level           string     `json:"level"`
	Section         string     `json:"section,omitempty"`
	DefaultLanguage string     `json:"defaultLanguage"`
	Questions       []Question `json:"questions"`
	Groups          []Group    `json:"groups"`
}

// Group is a set of questions with shared material.
type Group struct {
	ID        string     `json:"id"`
	Section   string     `json:"section"` // effective (own or set default)
	Level     string     `json:"level"`   // effective
	Text      string     `json:"text,omitempty"`
	Image     *Image     `json:"image,omitempty"`
	Audio     *Audio     `json:"audio,omitempty"`
	Tags      []string   `json:"tags,omitempty"`
	Questions []Question `json:"questions"`
	Line      int        `json:"-"`
}

// Question is a single question or a question inside a group.
// Section, Level, and Shuffle hold effective values with defaults applied.
type Question struct {
	ID           string     `json:"id"`
	Section      string     `json:"section"`
	Level        string     `json:"level"`
	Format       string     `json:"format"`
	Prompt       string     `json:"prompt,omitempty"`
	Options      []string   `json:"options,omitempty"`
	Answer       int        `json:"answer,omitempty"` // 1-based
	Shuffle      bool       `json:"shuffle"`
	Before       string     `json:"before,omitempty"`
	Tokens       []string   `json:"tokens,omitempty"`
	After        string     `json:"after,omitempty"`
	Alternatives [][]string `json:"alternatives,omitempty"`
	Image        *Image     `json:"image,omitempty"`
	Audio        *Audio     `json:"audio,omitempty"`
	Explanation  LangMap    `json:"explanation,omitempty"`
	Tags         []string   `json:"tags,omitempty"`
	Reference    string     `json:"reference,omitempty"`
	Line         int        `json:"-"`
}

// Image is an image reference.
type Image struct {
	File string  `json:"file"`
	Alt  LangMap `json:"alt,omitempty"`
}

// Audio is an audio reference.
type Audio struct {
	File       string `json:"file"`
	Transcript string `json:"transcript,omitempty"`
}

// LangText is one entry of a LangMap.
type LangText struct {
	Lang string
	Text string
}

// LangMap maps language codes to text. It keeps the source order because
// display falls back to the first entry.
type LangMap []LangText

// MarshalJSON writes a JSON object with keys in source order.
func (m LangMap) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, e := range m {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := json.Marshal(e.Lang)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(e.Text)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// QuestionCount returns the number of questions, single and grouped.
func (s *Set) QuestionCount() int {
	n := len(s.Questions)
	for _, g := range s.Groups {
		n += len(g.Questions)
	}
	return n
}
