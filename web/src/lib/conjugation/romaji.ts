/**
 * Romaji to hiragana while typing, for keyboards without a Japanese IME.
 * Hepburn and Kunrei spellings both work (shi/si, tsu/tu, ji/zi). ん: n
 * before a consonant, nn, or n'. Doubled consonants give っ. Unfinished
 * input (k, sh, ky) stays as typed until the next letter decides it.
 * Non-ASCII text (IME input, kanji) passes through unchanged.
 */

const BASE: Record<string, string> = {
  a: 'あ', i: 'い', u: 'う', e: 'え', o: 'お',
  ka: 'か', ki: 'き', ku: 'く', ke: 'け', ko: 'こ',
  ga: 'が', gi: 'ぎ', gu: 'ぐ', ge: 'げ', go: 'ご',
  sa: 'さ', shi: 'し', si: 'し', su: 'す', se: 'せ', so: 'そ',
  za: 'ざ', ji: 'じ', zi: 'じ', zu: 'ず', ze: 'ぜ', zo: 'ぞ',
  ta: 'た', chi: 'ち', ti: 'ち', tsu: 'つ', tu: 'つ', te: 'て', to: 'と',
  da: 'だ', di: 'ぢ', du: 'づ', de: 'で', do: 'ど',
  na: 'な', ni: 'に', nu: 'ぬ', ne: 'ね', no: 'の',
  ha: 'は', hi: 'ひ', fu: 'ふ', hu: 'ふ', he: 'へ', ho: 'ほ',
  ba: 'ば', bi: 'び', bu: 'ぶ', be: 'べ', bo: 'ぼ',
  pa: 'ぱ', pi: 'ぴ', pu: 'ぷ', pe: 'ぺ', po: 'ぽ',
  ma: 'ま', mi: 'み', mu: 'む', me: 'め', mo: 'も',
  ya: 'や', yu: 'ゆ', yo: 'よ',
  ra: 'ら', ri: 'り', ru: 'る', re: 'れ', ro: 'ろ',
  la: 'ら', li: 'り', lu: 'る', le: 'れ', lo: 'ろ',
  wa: 'わ', wo: 'を', vu: 'ゔ',
  sha: 'しゃ', shu: 'しゅ', she: 'しぇ', sho: 'しょ',
  ja: 'じゃ', ju: 'じゅ', je: 'じぇ', jo: 'じょ',
  cha: 'ちゃ', chu: 'ちゅ', che: 'ちぇ', cho: 'ちょ',
  fa: 'ふぁ', fi: 'ふぃ', fe: 'ふぇ', fo: 'ふぉ',
  xa: 'ぁ', xi: 'ぃ', xu: 'ぅ', xe: 'ぇ', xo: 'ぉ',
  xya: 'ゃ', xyu: 'ゅ', xyo: 'ょ', xtsu: 'っ', xtu: 'っ', ltu: 'っ', xwa: 'ゎ',
  '-': 'ー',
};

/** Consonants with a y-row (きゃ, しゃ, …), with the i-kana they start from. */
const Y_ROWS: Record<string, string> = {
  ky: 'き', gy: 'ぎ', sy: 'し', zy: 'じ', jy: 'じ', ty: 'ち', cy: 'ち', dy: 'ぢ',
  ny: 'に', hy: 'ひ', by: 'び', py: 'ぴ', my: 'み', ry: 'り', ly: 'り',
};

const TABLE: Record<string, string> = { ...BASE };
for (const [c, kana] of Object.entries(Y_ROWS)) {
  TABLE[`${c}a`] = `${kana}ゃ`;
  TABLE[`${c}u`] = `${kana}ゅ`;
  TABLE[`${c}o`] = `${kana}ょ`;
}

const LONGEST = Math.max(...Object.keys(TABLE).map((k) => k.length));
const CONSONANT = /^[bcdfghjklmpqrstvwxz]$/u;

/**
 * Converts romaji in s to hiragana. With final, a trailing n becomes ん
 * (use when the answer is submitted).
 */
export function romajiToKana(s: string, final = false): string {
  let out = '';
  let i = 0;
  while (i < s.length) {
    const c = (s[i] as string).toLowerCase();
    const next = s[i + 1]?.toLowerCase();
    if (c === 'n') {
      if (next === undefined) {
        out += final ? 'ん' : s[i];
        i++;
        continue;
      }
      if (next === 'n' || next === "'") {
        out += 'ん';
        i += 2;
        continue;
      }
      if (CONSONANT.test(next)) {
        out += 'ん';
        i++;
        continue;
      }
    } else if (CONSONANT.test(c) && (next === c || (c === 't' && next === 'c'))) {
      out += 'っ';
      i++;
      continue;
    }
    let matched = false;
    for (let len = LONGEST; len >= 1; len--) {
      const kana = TABLE[s.slice(i, i + len).toLowerCase()];
      if (kana !== undefined) {
        out += kana;
        i += len;
        matched = true;
        break;
      }
    }
    if (!matched) {
      out += s[i];
      i++;
    }
  }
  return out;
}

/**
 * Converts the text before the caret, so editing in the middle keeps the
 * rest. Returns the new value and caret position.
 */
export function convertAtCaret(value: string, caret: number): { value: string; caret: number } {
  const before = romajiToKana(value.slice(0, caret));
  return { value: before + value.slice(caret), caret: before.length };
}
