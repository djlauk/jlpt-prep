package content

import (
	"errors"
	"fmt"
	"unicode"
)

// CheckFurigana checks the furigana notation 漢字[かんじ] for well-formedness.
// Rendering happens in the frontend's central parser
// (web/src/lib/furigana/parse.ts); this check only gives errors a line number.
// Both follow the rules in docs/question-format.md.
func CheckFurigana(s string) error {
	rs := []rune(s)
	prevKanji := false
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case c == '\\' && i+1 < len(rs) && (rs[i+1] == '[' || rs[i+1] == ']'):
			i++ // escaped bracket is literal text
			prevKanji = false
		case c == '[':
			if !prevKanji {
				return fmt.Errorf("furigana %q must directly follow a kanji (escape a literal bracket as \\[)", readingAt(rs, i))
			}
			j := i + 1
			for j < len(rs) && rs[j] != ']' {
				if rs[j] == '[' {
					return errors.New("furigana brackets must not be nested")
				}
				j++
			}
			if j == len(rs) {
				return errors.New("furigana: '[' without closing ']'")
			}
			reading := rs[i+1 : j]
			if len(reading) == 0 {
				return errors.New("furigana reading is empty")
			}
			for _, k := range reading {
				if !IsKana(k) {
					return fmt.Errorf("furigana reading %q may contain only hiragana, katakana, and ー", string(reading))
				}
			}
			i = j
			prevKanji = false
		case c == ']':
			return errors.New("furigana: ']' without opening '[' (escape a literal bracket as \\])")
		default:
			prevKanji = IsKanji(c)
		}
	}
	return nil
}

// readingAt returns the bracketed text starting at rs[i] for messages.
func readingAt(rs []rune, i int) string {
	for j := i; j < len(rs) && j < i+20; j++ {
		if rs[j] == ']' {
			return string(rs[i : j+1])
		}
	}
	return string(rs[i:min(len(rs), i+10)])
}

// IsKanji reports whether r can carry a furigana reading.
func IsKanji(r rune) bool {
	return unicode.Is(unicode.Han, r) || r == '々' || r == '〆' || r == 'ヶ'
}

// IsKana reports whether r may appear in a furigana reading.
func IsKana(r rune) bool {
	return unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || r == 'ー'
}
