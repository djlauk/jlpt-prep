package content

import (
	"fmt"
	"strings"
	"time"
)

// Verb classes (docs/verb-format.md).
const (
	ClassIchidan = "ichidan"
	ClassGodan   = "godan"
	ClassSuru    = "suru"
	ClassKuru    = "kuru"
)

// VerbClasses lists the valid classes.
var VerbClasses = []string{ClassIchidan, ClassGodan, ClassSuru, ClassKuru}

// VerbForms lists the conjugation form keys in drill order. It mirrors
// VERB_FORM_KEYS in web/src/lib/conjugation/forms.ts; a test there checks the
// copy in docs/verb-format.md, a test here checks the same doc.
var VerbForms = []string{
	"masu", "masen", "mashita", "masen_deshita", "nai", "ta", "nakatta", "te", "tai", "mashou",
	"potential", "volitional", "imperative", "ba", "tara", "passive", "causative", "causative_passive", "naide", "nakute",
}

var verbKind = wordKind{noun: "verb", plural: "verbs", classes: VerbClasses, forms: VerbForms, check: checkVerb}

// VerbList is one loaded verb list. ID is the file name.
type VerbList struct {
	ID              string `json:"id"`
	Schema          int    `json:"schema"`
	Title           string `json:"title"`
	Level           string `json:"level"`
	DefaultLanguage string `json:"defaultLanguage"`
	Verbs           []Verb `json:"verbs"`
}

// Verb is one verb of a list.
type Verb struct {
	ID      string   `json:"id"`
	Verb    string   `json:"verb"` // dictionary form with furigana, 食[た]べる
	Class   string   `json:"class"`
	Level   string   `json:"level"` // the list's level unless set
	Meaning LangMap  `json:"meaning"`
	Tags    []string `json:"tags"`
	Skip    []string `json:"skip"` // forms not drilled for this verb
	Line    int      `json:"-"`
}

// Verbs is the result of loading all verb lists.
type Verbs struct {
	Lists    []*VerbList `json:"lists"`
	Problems []Problem   `json:"problems"` // File is "verbs/<name>"
	LoadedAt time.Time   `json:"loadedAt"`
}

// ParseVerbList parses and validates one verb list. A broken header skips
// the file (nil list); a broken verb skips only that verb.
func ParseVerbList(file string, data []byte) (*VerbList, []Problem) {
	l, problems := parseWordList(file, data, verbKind)
	if l == nil {
		return nil, problems
	}
	return verbList(file, l), problems
}

func verbList(id string, l *wordList) *VerbList {
	out := &VerbList{ID: id, Schema: l.schema, Title: l.title, Level: l.level, DefaultLanguage: l.language,
		Verbs: make([]Verb, 0, len(l.words))}
	for _, w := range l.words {
		out.Verbs = append(out.Verbs, Verb{ID: w.id, Verb: w.text, Class: w.class, Level: w.level,
			Meaning: w.meaning, Tags: w.tags, Skip: w.skip, Line: w.line})
	}
	return out
}

// checkVerb checks a dictionary form against its class.
func checkVerb(s, class string) error {
	if err := checkKana(s, "verb", "食[た]べる", false); err != nil {
		return err
	}
	reading := []rune(ReadingText(s))
	plain := PlainText(s)
	if len(reading) == 0 || len(plain) == 0 {
		return fmt.Errorf("verb %q: not a dictionary form", s)
	}
	switch class {
	case ClassSuru:
		if !strings.HasSuffix(plain, "する") {
			return fmt.Errorf("verb %q: class suru needs a verb ending in する", s)
		}
	case ClassKuru:
		segs := splitFurigana(s)
		last := segs[len(segs)-1]
		kanjiKuru := len(segs) >= 2 && last.reading == "" && last.base == "る" &&
			segs[len(segs)-2].reading == "く" && strings.HasSuffix(segs[len(segs)-2].base, "来")
		if !kanjiKuru && !strings.HasSuffix(plain, "くる") {
			return fmt.Errorf("verb %q: class kuru needs a verb ending in 来[く]る or くる", s)
		}
		if kanjiKuru && segs[len(segs)-2].base != "来" {
			return fmt.Errorf("verb %q: give 来 its own reading, e.g. 持[も]って来[く]る", s)
		}
	case ClassIchidan:
		n := len(reading)
		if n < 2 || reading[n-1] != 'る' || !strings.ContainsRune("いきぎしじちぢにひびぴみりえけげせぜてでねへべぺめれ", reading[n-2]) {
			return fmt.Errorf("verb %q: class ichidan needs a verb ending in an i- or e-sound plus る (いる, える)", s)
		}
	case ClassGodan:
		if !strings.ContainsRune("うくぐすつぬぶむる", reading[len(reading)-1]) {
			return fmt.Errorf("verb %q: class godan needs a verb ending in う, く, ぐ, す, つ, ぬ, ぶ, む, or る", s)
		}
	}
	if !strings.ContainsRune("うくぐすつぬぶむる", reading[len(reading)-1]) {
		return fmt.Errorf("verb %q: not a dictionary form", s)
	}
	return nil
}
