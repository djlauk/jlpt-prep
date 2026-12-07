import { describe, expect, it } from 'vitest';
import doc from '../../../../docs/adjective-format.md?raw';
import { furiganaReading, stripFurigana } from '../furigana/parse';
import { adjectiveFormApplies, conjugateAdjective, type AdjectiveClass, type ConjugationAdjective } from './adjective';
import { acceptedAnswers, checkAnswer } from './answer';
import { variantText } from './conjugate';
import { ADJECTIVE_FORMS, ADJECTIVE_FORM_KEYS, type AdjectiveFormKey } from './forms';

const adj = (text: string, cls: AdjectiveClass): ConjugationAdjective => ({ adjective: text, class: cls });

/** Kanji spellings of all variants, joined by |. */
function kanji(a: ConjugationAdjective, form: AdjectiveFormKey): string {
  return conjugateAdjective(a, form)
    .variants.map((x) => stripFurigana(variantText(x)))
    .join('|');
}

// One row per adjective: all forms in ADJECTIVE_FORM_KEYS order, alternatives
// joined by |. Before a noun, い-adjectives give the dictionary form (not drilled).
const FULL: [string, AdjectiveClass, string][] = [
  [
    '高[たか]い',
    'i',
    '高いです 高くないです|高くありません 高かったです 高くなかったです|高くありませんでした 高くない 高かった 高くなかった 高くて 高い 高く 高くなくて 高ければ 高かったら 高そう 高すぎる 高さ',
  ],
  [
    'いい',
    'i',
    'いいです よくないです|よくありません よかったです よくなかったです|よくありませんでした よくない よかった よくなかった よくて いい よく よくなくて よければ よかったら よさそう よすぎる よさ',
  ],
  [
    'かっこいい',
    'i',
    'かっこいいです かっこよくないです|かっこよくありません かっこよかったです かっこよくなかったです|かっこよくありませんでした かっこよくない かっこよかった かっこよくなかった かっこよくて かっこいい かっこよく かっこよくなくて かっこよければ かっこよかったら かっこよさそう かっこよすぎる かっこよさ',
  ],
  [
    '静[しず]か',
    'na',
    '静かです 静かじゃないです|静かじゃありません|静かではないです|静かではありません 静かでした 静かじゃなかったです|静かじゃありませんでした|静かではなかったです|静かではありませんでした 静かじゃない|静かではない 静かだった 静かじゃなかった|静かではなかった 静かで 静かな 静かに 静かじゃなくて|静かではなくて 静かなら|静かならば 静かだったら 静かそう 静かすぎる 静かさ',
  ],
];

describe('conjugateAdjective', () => {
  it.each(FULL)('%s (%s)', (text, cls, row) => {
    const want = row.split(' ');
    expect(want).toHaveLength(ADJECTIVE_FORM_KEYS.length);
    expect(ADJECTIVE_FORM_KEYS.map((f) => kanji(adj(text, cls), f))).toEqual(want);
  });

  it('reads 良[い]い as よ, keeping the kanji', () => {
    const [first] = conjugateAdjective(adj('良[い]い', 'i'), 'adj_negative').variants;
    expect(first && stripFurigana(variantText(first))).toBe('良くない');
    expect(first && furiganaReading(variantText(first))).toBe('よくない');
    // 良[よ]い is regular.
    expect(conjugateAdjective(adj('良[よ]い', 'i'), 'adj_negative').exception).toBeNull();
  });

  it('marks いい as an exception except where it stays いい', () => {
    expect(conjugateAdjective(adj('いい', 'i'), 'adj_past').exception).toBe('ii');
    expect(conjugateAdjective(adj('いい', 'i'), 'adj_polite').exception).toBeNull();
    // かわいい ends in いい too, but is regular.
    expect(kanji(adj('かわいい', 'i'), 'adj_negative')).toBe('かわいくない');
    expect(conjugateAdjective(adj('かわいい', 'i'), 'adj_negative').exception).toBeNull();
  });

  it('handles ない in そう and すぎる', () => {
    expect(kanji(adj('ない', 'i'), 'adj_sou')).toBe('なさそう');
    expect(kanji(adj('ない', 'i'), 'adj_sugiru')).toBe('なさすぎる');
    expect(kanji(adj('ない', 'i'), 'adj_past')).toBe('なかった');
    expect(conjugateAdjective(adj('ない', 'i'), 'adj_sou').exception).toBe('nai');
    expect(conjugateAdjective(adj('ない', 'i'), 'adj_past').exception).toBeNull();
  });

  it('handles 同じ before a noun', () => {
    expect(kanji(adj('同[おな]じ', 'na'), 'adj_attributive')).toBe('同じ');
    expect(conjugateAdjective(adj('同[おな]じ', 'na'), 'adj_attributive').exception).toBe('onaji');
    expect(kanji(adj('同[おな]じ', 'na'), 'adj_past')).toBe('同じだった');
  });

  it('treats な-adjectives ending in い by their class', () => {
    expect(kanji(adj('きれい', 'na'), 'adj_negative')).toBe('きれいじゃない|きれいではない');
    expect(kanji(adj('嫌[きら]い', 'na'), 'adj_attributive')).toBe('嫌いな');
  });

  it('skips before a noun for い-adjectives only', () => {
    expect(adjectiveFormApplies('i', 'adj_attributive')).toBe(false);
    expect(adjectiveFormApplies('na', 'adj_attributive')).toBe(true);
    expect(adjectiveFormApplies('i', 'adj_te')).toBe(true);
  });

  it('splits stem and ending', () => {
    expect(conjugateAdjective(adj('高[たか]い', 'i'), 'adj_negative').variants[0]).toEqual({ stem: '高[たか]', suffix: 'くない' });
    expect(conjugateAdjective(adj('静[しず]か', 'na'), 'adj_te').variants[0]).toEqual({ stem: '静[しず]か', suffix: 'で' });
  });
});

describe('adjective answers', () => {
  it('accepts kanji, kana, and katakana words typed either way', () => {
    const takai = conjugateAdjective(adj('高[たか]い', 'i'), 'adj_negative');
    expect(acceptedAnswers(takai)).toEqual(['高くない', 'たかくない']);
    const handsome = conjugateAdjective(adj('ハンサム', 'na'), 'adj_attributive');
    expect(checkAnswer(handsome, 'ハンサムな').correct).toBe(true);
    expect(checkAnswer(handsome, 'はんさむな').correct).toBe(true);
  });

  it('accepts じゃ and では', () => {
    const shizuka = conjugateAdjective(adj('静[しず]か', 'na'), 'adj_polite_past_negative');
    for (const a of ['静かじゃなかったです', 'しずかではありませんでした', '静かじゃありませんでした']) {
      expect(checkAnswer(shizuka, a).correct).toBe(true);
    }
  });

  it('hints at 〜いでした', () => {
    const takai = conjugateAdjective(adj('高[たか]い', 'i'), 'adj_polite_past');
    expect(checkAnswer(takai, '高いでした')).toEqual({ correct: false, hint: 'ideshita', normalized: '高いでした' });
    expect(checkAnswer(takai, 'たかいでした').hint).toBe('ideshita');
    expect(checkAnswer(takai, '高かったでした').hint).toBeNull();
    expect(checkAnswer(conjugateAdjective(adj('静[しず]か', 'na'), 'adj_polite_past'), '静かでした').correct).toBe(true);
  });
});

describe('adjective forms', () => {
  it('match the table in docs/adjective-format.md', () => {
    const rows = [...doc.matchAll(/^\| `([a-z_]+)` \| (N[1-5]) \|/gmu)].map((m) => `${m[1]} ${m[2]}`);
    expect(rows).toEqual(ADJECTIVE_FORMS.map((f) => `${f.key} ${f.level}`));
  });
});
