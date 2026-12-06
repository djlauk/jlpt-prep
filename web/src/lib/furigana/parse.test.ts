import { describe, expect, it } from 'vitest';
import { furiganaReading, isKanji, parseFurigana, stripFurigana, type Segment } from './parse';

const t = (text: string): Segment => ({ kind: 'text', text });
const r = (base: string, reading: string): Segment => ({ kind: 'ruby', base, reading });

describe('parseFurigana', () => {
  it.each<[string, Segment[]]>([
    ['', []],
    ['ひらがなだけ', [t('ひらがなだけ')]],
    ['漢字[かんじ]', [r('漢字', 'かんじ')]],
    ['日本語[にほんご]を勉強[べんきょう]します', [r('日本語', 'にほんご'), t('を'), r('勉強', 'べんきょう'), t('します')]],
    ['大学[だいがく]生[せい]', [r('大学', 'だいがく'), r('生', 'せい')]],
    ['お茶[ちゃ]', [t('お'), r('茶', 'ちゃ')]],
    ['時々[ときどき]', [r('時々', 'ときどき')]],
    ['三ヶ月[さんかげつ]', [r('三ヶ月', 'さんかげつ')]],
    ['東京[トウキョウ]', [r('東京', 'トウキョウ')]],
    ['A漢字[かんじ]B', [t('A'), r('漢字', 'かんじ'), t('B')]],
    ['𠮟[しか]る', [r('𠮟', 'しか'), t('る')]],
  ])('%s', (input, want) => {
    expect(parseFurigana(input)).toEqual(want);
  });

  it('attaches the reading to the kanji only (okurigana)', () => {
    expect(parseFurigana('食[た]べる')).toEqual([r('食', 'た'), t('べる')]);
    expect(parseFurigana('新[あたら]しい')).toEqual([r('新', 'あたら'), t('しい')]);
  });

  it('takes only the kanji run directly before the bracket', () => {
    expect(parseFurigana('私は学生[がくせい]')).toEqual([t('私は'), r('学生', 'がくせい')]);
  });

  it('handles escaped brackets as text', () => {
    expect(parseFurigana('\\[注\\] 漢字[かんじ]')).toEqual([t('[注] '), r('漢字', 'かんじ')]);
    expect(parseFurigana('漢字\\[かんじ\\]')).toEqual([t('漢字[かんじ]')]);
  });

  it('keeps full-width brackets as text', () => {
    expect(parseFurigana('漢字［かんじ］')).toEqual([t('漢字［かんじ］')]);
  });

  it.each([
    '[かんじ]',
    'ひらがな[ひらがな]',
    '漢字[]',
    '漢字[kanji]',
    '漢字[かん じ]',
    '漢字[かんじ',
    '漢字]',
  ])('keeps malformed notation as text: %s', (input) => {
    expect(parseFurigana(input)).toEqual([t(input)]);
  });

  it('does not chain a second reading onto the same kanji', () => {
    expect(parseFurigana('漢字[かんじ][よみ]')).toEqual([r('漢字', 'かんじ'), t('[よみ]')]);
  });

  it('keeps a lone backslash', () => {
    expect(parseFurigana('a\\b')).toEqual([t('a\\b')]);
  });
});

describe('stripFurigana', () => {
  it('removes readings', () => {
    expect(stripFurigana('毎日[まいにち]日本語[にほんご]を勉強[べんきょう]して')).toBe('毎日日本語を勉強して');
  });
});

describe('furiganaReading', () => {
  it('replaces annotated kanji by their reading', () => {
    expect(furiganaReading('持[も]って来[こ]られる')).toBe('もってこられる');
  });

  it('keeps kanji without reading', () => {
    expect(furiganaReading('漢字を書[か]く')).toBe('漢字をかく');
  });
});

describe('isKanji', () => {
  it('accepts kanji and iteration marks', () => {
    for (const ch of ['漢', '々', '〆', 'ヶ', '𠮟']) expect(isKanji(ch)).toBe(true);
  });

  it('rejects kana, Latin, and punctuation', () => {
    for (const ch of ['か', 'カ', 'ー', 'a', '。', '[']) expect(isKanji(ch)).toBe(false);
  });
});
