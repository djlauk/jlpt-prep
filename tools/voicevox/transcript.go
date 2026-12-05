package main

import (
	"strings"

	"github.com/djlauk/jlpt-prep/internal/content"
)

// narrator is the speaker of transcript lines without a known label.
const narrator = "narrator"

// line is one spoken line of a transcript.
type line struct {
	Speaker string // a label from the voices file, or narrator
	Text    string // text sent to the engine
}

// splitTranscript splits a transcript into spoken lines. A line starting with
// a known label and a colon (女：…, 男の人:…) belongs to that speaker; any
// other line is the narrator's. Furigana is removed, or with readings the
// annotated kanji are replaced by their reading. Empty lines are skipped.
func splitTranscript(transcript string, labels map[string]bool, readings bool) []line {
	text := content.PlainText
	if readings {
		text = content.ReadingText
	}
	var out []line
	for raw := range strings.Lines(transcript) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		speaker, rest := narrator, raw
		if i := strings.IndexAny(raw, "：:"); i > 0 {
			label := strings.TrimSpace(content.PlainText(raw[:i]))
			if labels[label] && label != narrator {
				speaker = label
				rest = strings.TrimSpace(raw[i+colonLen(raw[i:]):])
			}
		}
		if t := text(rest); t != "" {
			out = append(out, line{Speaker: speaker, Text: t})
		}
	}
	return out
}

// markQuestions ends sentences that close with the question particle か
// with "？", so the engine lets the pitch rise. With "。" it reads them
// as statements.
func markQuestions(s string) string {
	s = strings.ReplaceAll(s, "か。", "か？")
	if strings.HasSuffix(s, "か") {
		s += "？"
	}
	return s
}

// colonLen returns the byte length of the colon (full-width or ASCII) that
// starts s.
func colonLen(s string) int {
	if strings.HasPrefix(s, "：") {
		return len("：")
	}
	return 1
}

// pause returns the silence in seconds between two consecutive lines: longer
// where the narrator starts or ends, shorter between dialogue speakers.
func pause(a, b line, p pauses) float64 {
	if a.Speaker == narrator || b.Speaker == narrator {
		return p.Narrator
	}
	return p.Speakers
}
