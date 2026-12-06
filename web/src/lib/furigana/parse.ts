/**
 * Central furigana parser: the notation 漢字[かんじ] becomes ruby segments.
 * Rules: docs/question-format.md ("Text and furigana"). The Go validator
 * (internal/content/furigana.go) checks the same rules on load.
 *
 * Malformed notation never throws: it is kept as plain text, so a broken
 * question still shows something readable.
 */

export type Segment = { kind: 'text'; text: string } | { kind: 'ruby'; base: string; reading: string };

const KANJI = /^[\p{Script=Han}々〆ヶ]$/u;
const READING = /^[\p{Script=Hiragana}\p{Script=Katakana}ー]+$/u;

export function isKanji(ch: string): boolean {
  return KANJI.test(ch);
}

export function parseFurigana(input: string): Segment[] {
  const chars = Array.from(input); // code points, so rare kanji (surrogate pairs) stay whole
  const out: Segment[] = [];
  let text: string[] = []; // pending plain text
  let runStart = -1; // index in `text` where the current kanji run starts

  const flush = (upTo = text.length) => {
    if (upTo > 0) pushText(out, text.slice(0, upTo).join(''));
    text = text.slice(upTo);
  };
  const append = (ch: string, kanji: boolean) => {
    if (kanji) {
      if (runStart < 0) runStart = text.length;
    } else {
      runStart = -1;
    }
    text.push(ch);
  };

  for (let i = 0; i < chars.length; i++) {
    const ch = chars[i] as string;
    const next = chars[i + 1];
    if (ch === '\\' && (next === '[' || next === ']')) {
      append(next, false);
      i++;
      continue;
    }
    if (ch === '[' && runStart >= 0) {
      const close = chars.indexOf(']', i + 1);
      const reading = close < 0 ? '' : chars.slice(i + 1, close).join('');
      if (close >= 0 && READING.test(reading)) {
        const base = text.slice(runStart).join('');
        flush(runStart);
        text = [];
        out.push({ kind: 'ruby', base, reading });
        runStart = -1;
        i = close;
        continue;
      }
    }
    append(ch, isKanji(ch));
  }
  flush();
  return out;
}

function pushText(out: Segment[], s: string) {
  const last = out[out.length - 1];
  if (last?.kind === 'text') last.text += s;
  else out.push({ kind: 'text', text: s });
}

/** Text with annotated kanji replaced by their reading: 漢字[かんじ] becomes かんじ. */
export function furiganaReading(input: string): string {
  return parseFurigana(input)
    .map((s) => (s.kind === 'ruby' ? s.reading : s.text))
    .join('');
}

/** Text without readings: 漢字[かんじ] becomes 漢字. */
export function stripFurigana(input: string): string {
  return parseFurigana(input)
    .map((s) => (s.kind === 'ruby' ? s.base : s.text))
    .join('');
}
