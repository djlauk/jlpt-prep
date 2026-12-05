package content

import (
	"errors"
	"fmt"
	"slices"
	"strings"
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

// furiganaSegment is plain text (reading empty) or a kanji base with reading.
type furiganaSegment struct {
	base, reading string
}

// splitFurigana mirrors parseFurigana in web/src/lib/furigana/parse.ts:
// a reading belongs to the kanji run directly before it. Malformed notation
// stays plain text.
func splitFurigana(s string) []furiganaSegment {
	rs := []rune(s)
	var out []furiganaSegment
	var text []rune
	runStart := -1
	flush := func(upTo int) {
		if upTo > 0 {
			out = append(out, furiganaSegment{base: string(text[:upTo])})
		}
		text = append([]rune(nil), text[upTo:]...)
	}
	appendRune := func(c rune, kanji bool) {
		if !kanji {
			runStart = -1
		} else if runStart < 0 {
			runStart = len(text)
		}
		text = append(text, c)
	}
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if c == '\\' && i+1 < len(rs) && (rs[i+1] == '[' || rs[i+1] == ']') {
			appendRune(rs[i+1], false)
			i++
			continue
		}
		if c == '[' && runStart >= 0 {
			if j := slices.Index(rs[i+1:], ']'); j > 0 && allKana(rs[i+1:i+1+j]) {
				base := string(text[runStart:])
				flush(runStart)
				text = nil
				out = append(out, furiganaSegment{base: base, reading: string(rs[i+1 : i+1+j])})
				runStart = -1
				i += j + 1
				continue
			}
		}
		appendRune(c, IsKanji(c))
	}
	flush(len(text))
	return out
}

func allKana(rs []rune) bool {
	for _, r := range rs {
		if !IsKana(r) {
			return false
		}
	}
	return true
}

// PlainText removes furigana: 漢字[かんじ] becomes 漢字.
func PlainText(s string) string {
	var b strings.Builder
	for _, seg := range splitFurigana(s) {
		b.WriteString(seg.base)
	}
	return b.String()
}

// ReadingText replaces annotated kanji by their reading: 漢字[かんじ] becomes
// かんじ. Kanji without furigana stay as they are.
func ReadingText(s string) string {
	var b strings.Builder
	for _, seg := range splitFurigana(s) {
		if seg.reading != "" {
			b.WriteString(seg.reading)
		} else {
			b.WriteString(seg.base)
		}
	}
	return b.String()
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
