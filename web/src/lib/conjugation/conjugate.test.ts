import { describe, expect, it } from 'vitest';
import doc from '../../../../docs/verb-format.md?raw';
import { furiganaReading, stripFurigana } from '../furigana/parse';
import { acceptedAnswers, checkAnswer, normalizeAnswer } from './answer';
import { conjugate, variantText, type ConjugationVerb, type VerbClass } from './conjugate';
import { VERB_FORMS, VERB_FORM_KEYS as FORM_KEYS, type VerbFormKey } from './forms';

const verb = (text: string, cls: VerbClass): ConjugationVerb => ({ verb: text, class: cls });

/** Kanji spellings of all variants, joined by |. */
function kanji(vb: ConjugationVerb, form: VerbFormKey): string {
  return conjugate(vb, form)
    .variants.map((x) => stripFurigana(variantText(x)))
    .join('|');
}

// One row per verb: all forms in FORM_KEYS order, alternatives joined by |.
const FULL: [string, VerbClass, string][] = [
  ['食[た]べる', 'ichidan', '食べます 食べません 食べました 食べませんでした 食べない 食べた 食べなかった 食べて 食べたい 食べましょう 食べられる 食べよう 食べろ 食べれば 食べたら 食べられる 食べさせる 食べさせられる 食べないで 食べなくて'],
  ['書[か]く', 'godan', '書きます 書きません 書きました 書きませんでした 書かない 書いた 書かなかった 書いて 書きたい 書きましょう 書ける 書こう 書け 書けば 書いたら 書かれる 書かせる 書かせられる|書かされる 書かないで 書かなくて'],
  ['買[か]う', 'godan', '買います 買いません 買いました 買いませんでした 買わない 買った 買わなかった 買って 買いたい 買いましょう 買える 買おう 買え 買えば 買ったら 買われる 買わせる 買わせられる|買わされる 買わないで 買わなくて'],
  ['泳[およ]ぐ', 'godan', '泳ぎます 泳ぎません 泳ぎました 泳ぎませんでした 泳がない 泳いだ 泳がなかった 泳いで 泳ぎたい 泳ぎましょう 泳げる 泳ごう 泳げ 泳げば 泳いだら 泳がれる 泳がせる 泳がせられる|泳がされる 泳がないで 泳がなくて'],
  ['話[はな]す', 'godan', '話します 話しません 話しました 話しませんでした 話さない 話した 話さなかった 話して 話したい 話しましょう 話せる 話そう 話せ 話せば 話したら 話される 話させる 話させられる 話さないで 話さなくて'],
  ['待[ま]つ', 'godan', '待ちます 待ちません 待ちました 待ちませんでした 待たない 待った 待たなかった 待って 待ちたい 待ちましょう 待てる 待とう 待て 待てば 待ったら 待たれる 待たせる 待たせられる|待たされる 待たないで 待たなくて'],
  ['死[し]ぬ', 'godan', '死にます 死にません 死にました 死にませんでした 死なない 死んだ 死ななかった 死んで 死にたい 死にましょう 死ねる 死のう 死ね 死ねば 死んだら 死なれる 死なせる 死なせられる|死なされる 死なないで 死ななくて'],
  ['遊[あそ]ぶ', 'godan', '遊びます 遊びません 遊びました 遊びませんでした 遊ばない 遊んだ 遊ばなかった 遊んで 遊びたい 遊びましょう 遊べる 遊ぼう 遊べ 遊べば 遊んだら 遊ばれる 遊ばせる 遊ばせられる|遊ばされる 遊ばないで 遊ばなくて'],
  ['読[よ]む', 'godan', '読みます 読みません 読みました 読みませんでした 読まない 読んだ 読まなかった 読んで 読みたい 読みましょう 読める 読もう 読め 読めば 読んだら 読まれる 読ませる 読ませられる|読まされる 読まないで 読まなくて'],
  ['帰[かえ]る', 'godan', '帰ります 帰りません 帰りました 帰りませんでした 帰らない 帰った 帰らなかった 帰って 帰りたい 帰りましょう 帰れる 帰ろう 帰れ 帰れば 帰ったら 帰られる 帰らせる 帰らせられる|帰らされる 帰らないで 帰らなくて'],
  ['行[い]く', 'godan', '行きます 行きません 行きました 行きませんでした 行かない 行った 行かなかった 行って 行きたい 行きましょう 行ける 行こう 行け 行けば 行ったら 行かれる 行かせる 行かせられる|行かされる 行かないで 行かなくて'],
  ['する', 'suru', 'します しません しました しませんでした しない した しなかった して したい しましょう できる しよう しろ すれば したら される させる させられる しないで しなくて'],
  ['勉強[べんきょう]する', 'suru', '勉強します 勉強しません 勉強しました 勉強しませんでした 勉強しない 勉強した 勉強しなかった 勉強して 勉強したい 勉強しましょう 勉強できる 勉強しよう 勉強しろ 勉強すれば 勉強したら 勉強される 勉強させる 勉強させられる 勉強しないで 勉強しなくて'],
  ['来[く]る', 'kuru', '来ます 来ません 来ました 来ませんでした 来ない 来た 来なかった 来て 来たい 来ましょう 来られる 来よう 来い 来れば 来たら 来られる 来させる 来させられる 来ないで 来なくて'],
  ['くる', 'kuru', 'きます きません きました きませんでした こない きた こなかった きて きたい きましょう こられる こよう こい くれば きたら こられる こさせる こさせられる こないで こなくて'],
];

describe('conjugate', () => {
  it.each(FULL)('%s (%s)', (text, cls, row) => {
    const want = row.split(' ');
    expect(want).toHaveLength(FORM_KEYS.length);
    const got = FORM_KEYS.map((f) => kanji(verb(text, cls), f));
    expect(got).toEqual(want);
  });

  it('changes the reading of 来', () => {
    const readings = FORM_KEYS.map((f) => {
      const [first] = conjugate(verb('持[も]って来[く]る', 'kuru'), f).variants;
      return first ? furiganaReading(variantText(first)) : '';
    });
    expect(readings).toEqual(
      'もってきます もってきません もってきました もってきませんでした もってこない もってきた もってこなかった もってきて もってきたい もってきましょう もってこられる もってこよう もってこい もってくれば もってきたら もってこられる もってこさせる もってこさせられる もってこないで もってこなくて'.split(' '),
    );
  });

  it('handles 行く in compounds and kana', () => {
    expect(kanji(verb('持[も]って行[い]く', 'godan'), 'te')).toBe('持って行って');
    expect(kanji(verb('いく', 'godan'), 'ta')).toBe('いった');
    expect(kanji(verb('でていく', 'godan'), 'tara')).toBe('でていったら');
    expect(conjugate(verb('行[い]く', 'godan'), 'te').exception).toBe('iku');
    // 書く ends in く too, but is regular.
    expect(conjugate(verb('書[か]く', 'godan'), 'te').exception).toBeNull();
  });

  it('handles ある', () => {
    const aru = verb('ある', 'godan');
    expect(kanji(aru, 'nakute')).toBe('なくて');
    expect(['nai', 'nakatta', 'naide', 'ta', 'te', 'masu', 'ba'].map((f) => kanji(aru, f as VerbFormKey))).toEqual([
      'ない',
      'なかった',
      'ないで',
      'あった',
      'あって',
      'あります',
      'あれば',
    ]);
    expect(conjugate(aru, 'nai').exception).toBe('aru');
  });

  it.each([
    ['くださる', 'くださいます くださいません くださいました くださいませんでした くださりたい くださいましょう ください くださらない くださって'],
    ['いらっしゃる', 'いらっしゃいます いらっしゃいません いらっしゃいました いらっしゃいませんでした いらっしゃりたい いらっしゃいましょう いらっしゃい いらっしゃらない いらっしゃって'],
    ['下[くだ]さる', '下さいます 下さいません 下さいました 下さいませんでした 下さりたい 下さいましょう 下さい 下さらない 下さって'],
    ['おっしゃる', 'おっしゃいます おっしゃいません おっしゃいました おっしゃいませんでした おっしゃりたい おっしゃいましょう おっしゃい おっしゃらない おっしゃって'],
    ['なさる', 'なさいます なさいません なさいました なさいませんでした なさりたい なさいましょう なさい なさらない なさって'],
  ])('handles the honorific %s', (text, row) => {
    const forms = ['masu', 'masen', 'mashita', 'masen_deshita', 'tai', 'mashou', 'imperative', 'nai', 'te'] as const;
    expect(forms.map((f) => kanji(verb(text, 'godan'), f))).toEqual(row.split(' '));
    expect(conjugate(verb(text, 'godan'), 'imperative').exception).toBe('honorific');
  });

  it('handles くれる', () => {
    expect(kanji(verb('くれる', 'ichidan'), 'imperative')).toBe('くれ');
    expect(conjugate(verb('くれる', 'ichidan'), 'imperative').exception).toBe('kureru');
    expect(kanji(verb('入[い]れる', 'ichidan'), 'imperative')).toBe('入れろ');
  });

  it('marks する and 来る as exceptions', () => {
    expect(conjugate(verb('する', 'suru'), 'nai').exception).toBe('suru');
    expect(conjugate(verb('来[く]る', 'kuru'), 'nai').exception).toBe('kuru');
    expect(conjugate(verb('食[た]べる', 'ichidan'), 'nai').exception).toBeNull();
  });

  it('splits stem and ending', () => {
    expect(conjugate(verb('書[か]く', 'godan'), 'nai').variants[0]).toEqual({ stem: '書[か]か', suffix: 'ない' });
  });
});

describe('answers', () => {
  const taberu = conjugate(verb('食[た]べる', 'ichidan'), 'potential');

  it('accepts the kanji spelling and kana', () => {
    expect(acceptedAnswers(taberu)).toEqual(['食べられる', 'たべられる']);
    expect(checkAnswer(taberu, '食べられる').correct).toBe(true);
    expect(checkAnswer(taberu, 'たべられる').correct).toBe(true);
  });

  it('reads katakana as hiragana and ignores spaces and width', () => {
    expect(checkAnswer(taberu, ' タベラレル ').correct).toBe(true);
    expect(checkAnswer(taberu, 'ﾀﾍﾞﾗﾚﾙ').correct).toBe(true);
    expect(normalizeAnswer('カー')).toBe('かー');
  });

  it('rejects mixed spellings and empty input', () => {
    const benkyou = conjugate(verb('勉強[べんきょう]する', 'suru'), 'causative_passive');
    expect(checkAnswer(benkyou, '勉強させられる').correct).toBe(true);
    expect(checkAnswer(benkyou, 'べんきょうさせられる').correct).toBe(true);
    expect(checkAnswer(benkyou, '勉きょうさせられる').correct).toBe(false);
    expect(checkAnswer(taberu, '').correct).toBe(false);
  });

  it('accepts both causative-passive forms of godan verbs', () => {
    const kaku = conjugate(verb('書[か]く', 'godan'), 'causative_passive');
    expect(checkAnswer(kaku, '書かせられる').correct).toBe(true);
    expect(checkAnswer(kaku, 'かかされる').correct).toBe(true);
    const hanasu = conjugate(verb('話[はな]す', 'godan'), 'causative_passive');
    expect(checkAnswer(hanasu, '話さされる').correct).toBe(false);
  });

  it('hints at the potential without ら', () => {
    expect(checkAnswer(taberu, '食べれる')).toEqual({ correct: false, hint: 'ranuki', normalized: '食べれる' });
    expect(checkAnswer(conjugate(verb('来[く]る', 'kuru'), 'potential'), 'これる').hint).toBe('ranuki');
    expect(checkAnswer(taberu, '食べる').hint).toBeNull();
  });
});

describe('forms', () => {
  it('match the table in docs/verb-format.md', () => {
    const rows = [...doc.matchAll(/^\| `([a-z_]+)` \| (N[1-5]) \|/gmu)].map((m) => `${m[1]} ${m[2]}`);
    expect(rows).toEqual(VERB_FORMS.map((f) => `${f.key} ${f.level}`));
  });
});
