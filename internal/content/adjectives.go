package content

import (
	"fmt"
	"strings"
	"time"
)

// Adjective classes (docs/adjective-format.md).
const (
	ClassI  = "i"
	ClassNa = "na"
)

// AdjectiveClasses lists the valid classes.
var AdjectiveClasses = []string{ClassI, ClassNa}

// AdjectiveForms lists the adjective form keys in drill order. It mirrors
// ADJECTIVE_FORM_KEYS in web/src/lib/conjugation/forms.ts; tests on both
// sides check the table in docs/adjective-format.md. The adj_ prefix keeps
// them apart from verb forms in events.
var AdjectiveForms = []string{
	"adj_polite", "adj_polite_negative", "adj_polite_past", "adj_polite_past_negative",
	"adj_negative", "adj_past", "adj_past_negative", "adj_te", "adj_attributive", "adj_adverb",
	"adj_nakute", "adj_ba", "adj_tara", "adj_sou", "adj_sugiru", "adj_sa",
}

var adjectiveKind = wordKind{noun: "adjective", plural: "adjectives", classes: AdjectiveClasses,
	forms: AdjectiveForms, check: checkAdjective}

// AdjectiveList is one loaded adjective list. ID is the file name.
type AdjectiveList struct {
	ID              string      `json:"id"`
	Schema          int         `json:"schema"`
	Title           string      `json:"title"`
	Level           string      `json:"level"`
	DefaultLanguage string      `json:"defaultLanguage"`
	Adjectives      []Adjective `json:"adjectives"`
}

// Adjective is one adjective of a list.
type Adjective struct {
	ID        string   `json:"id"`
	Adjective string   `json:"adjective"` // dictionary form with furigana, 高[たか]い, 静[しず]か
	Class     string   `json:"class"`
	Level     string   `json:"level"` // the list's level unless set
	Meaning   LangMap  `json:"meaning"`
	Tags      []string `json:"tags"`
	Skip      []string `json:"skip"` // forms not drilled for this adjective
	Line      int      `json:"-"`
}

// Adjectives is the result of loading all adjective lists.
type Adjectives struct {
	Lists    []*AdjectiveList `json:"lists"`
	Problems []Problem        `json:"problems"` // File is "adjectives/<name>"
	LoadedAt time.Time        `json:"loadedAt"`
}

// ParseAdjectiveList parses and validates one adjective list. A broken
// header skips the file (nil list); a broken adjective skips only that one.
func ParseAdjectiveList(file string, data []byte) (*AdjectiveList, []Problem) {
	l, problems := parseWordList(file, data, adjectiveKind)
	if l == nil {
		return nil, problems
	}
	return adjectiveList(file, l), problems
}

func adjectiveList(id string, l *wordList) *AdjectiveList {
	out := &AdjectiveList{ID: id, Schema: l.schema, Title: l.title, Level: l.level, DefaultLanguage: l.language,
		Adjectives: make([]Adjective, 0, len(l.words))}
	for _, w := range l.words {
		out.Adjectives = append(out.Adjectives, Adjective{ID: w.id, Adjective: w.text, Class: w.class, Level: w.level,
			Meaning: w.meaning, Tags: w.tags, Skip: w.skip, Line: w.line})
	}
	return out
}

// checkAdjective checks a dictionary form against its class. A な-adjective
// may end in い too (きれい, 嫌い), so only class i is checked.
func checkAdjective(s, class string) error {
	if err := checkKana(s, "adjective", "高[たか]い", true); err != nil {
		return err
	}
	if PlainText(s) == "" {
		return fmt.Errorf("adjective %q: empty", s)
	}
	if class == ClassI && (!strings.HasSuffix(PlainText(s), "い") || !strings.HasSuffix(ReadingText(s), "い")) {
		return fmt.Errorf("adjective %q: class i needs an adjective ending in い, outside the furigana (高[たか]い)", s)
	}
	return nil
}
