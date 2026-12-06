import { describe, expect, it } from 'vitest';
import { convertAtCaret, romajiToKana } from './romaji';

/** Types s one character at a time, converting after every key. */
function typed(s: string): string {
  let value = '';
  for (const ch of s) value = convertAtCaret(value + ch, value.length + 1).value;
  return romajiToKana(value, true);
}

describe('romajiToKana', () => {
  it.each([
    ['tabesaserareru', 'たべさせられる'],
    ['kakasareru', 'かかされる'],
    ['hanashimashou', 'はなしましょう'],
    ['hanasimasyou', 'はなしましょう'],
    ['matte', 'まって'],
    ['itta', 'いった'],
    ['yonde', 'よんで'],
    ['shinda', 'しんだ'],
    ['benkyousuru', 'べんきょうする'],
    ['kimasendeshita', 'きませんでした'],
    ['tsukau', 'つかう'],
    ['tukau', 'つかう'],
    ['chotto', 'ちょっと'],
    ['matcha', 'まっちゃ'],
    ['jisho', 'じしょ'],
    ['zisyo', 'じしょ'],
    ['kyou', 'きょう'],
    ['konnnichiha', 'こんにちは'],
    ["kon'ya", 'こんや'],
    ['ra-men', 'らーめん'],
    ['TABERU', 'たべる'],
    ['ikanaide', 'いかないで'],
    ['oyoganakatta', 'およがなかった'],
  ])('%s → %s', (romaji, kana) => {
    expect(romajiToKana(romaji, true)).toBe(kana);
    expect(typed(romaji)).toBe(kana);
  });

  it('keeps unfinished input until the next letter', () => {
    expect(romajiToKana('tabe')).toBe('たべ');
    expect(romajiToKana('tabes')).toBe('たべs');
    expect(romajiToKana('tabesh')).toBe('たべsh');
    expect(romajiToKana('yon')).toBe('よn');
    expect(romajiToKana('yon', true)).toBe('よん');
    expect(romajiToKana('kk')).toBe('っk');
  });

  it('leaves kana, kanji, and other text alone', () => {
    expect(romajiToKana('食べられる')).toBe('食べられる');
    expect(romajiToKana('食べrareru')).toBe('食べられる');
    expect(romajiToKana('q1!')).toBe('q1!');
  });
});

describe('convertAtCaret', () => {
  it('converts only before the caret', () => {
    expect(convertAtCaret('kaあkaka', 2)).toEqual({ value: 'かあkaka', caret: 1 });
  });
});
