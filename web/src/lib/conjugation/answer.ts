/**
 * Checking typed answers: the kanji spelling or all kana count, katakana is
 * read as hiragana. Rules: docs/verb-format.md ("Accepted answers").
 */

import { furiganaReading, stripFurigana } from '../furigana/parse';
import { variantText, type Conjugation, type Hint } from './conjugate';

/** NFKC, no whitespace, katakana as hiragana (ー stays). */
export function normalizeAnswer(s: string): string {
  return Array.from(s.normalize('NFKC').replace(/\s+/gu, ''))
    .map((ch) => {
      const code = ch.codePointAt(0) ?? 0;
      return code >= 0x30a1 && code <= 0x30f6 ? String.fromCodePoint(code - 0x60) : ch;
    })
    .join('');
}

/** Kanji spelling and kana reading of furigana text, normalized. */
function spellings(text: string): string[] {
  return [normalizeAnswer(stripFurigana(text)), normalizeAnswer(furiganaReading(text))];
}

/** All accepted answers, normalized, without duplicates. */
export function acceptedAnswers(c: Conjugation): string[] {
  return [...new Set(c.variants.flatMap((x) => spellings(variantText(x))))];
}

export interface Checked {
  correct: boolean;
  /** Why a wrong answer is close, if it is a known near-miss. */
  hint: Hint['hint'] | null;
  /** The input as compared. */
  normalized: string;
}

export function checkAnswer(c: Conjugation, typed: string): Checked {
  const normalized = normalizeAnswer(typed);
  if (normalized !== '' && acceptedAnswers(c).includes(normalized)) {
    return { correct: true, hint: null, normalized };
  }
  const near = c.hints.find((h) => spellings(variantText(h.variant)).includes(normalized));
  return { correct: false, hint: near?.hint ?? null, normalized };
}
