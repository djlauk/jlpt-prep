/**
 * Adjective conjugation rules, in furigana notation like the verb rules
 * (conjugate.ts). Classes and exceptions: docs/adjective-format.md.
 */

import { result, v, type Conjugation, type Exception, type Hint, type Variant } from './conjugate';
import type { AdjectiveFormKey } from './forms';

export type AdjectiveClass = 'i' | 'na';

export interface ConjugationAdjective {
  adjective: string;
  class: AdjectiveClass;
}

/** いい and its compounds; group 1 is the prefix, group 2 the いい. */
const II = /^(かっこ|かっこう|格好\[かっこう?\])?(いい|良\[い\]い)$/u;
const NAI = /^(ない|無\[な\]い)$/u;
const ONAJI = /^(同\[おな\]じ|おなじ)$/u;

/** False for forms a class doesn't drill: before a noun, an い-adjective is its dictionary form. */
export function adjectiveFormApplies(cls: AdjectiveClass, form: AdjectiveFormKey): boolean {
  return !(cls === 'i' && form === 'adj_attributive');
}

/** Builds all accepted answers of an adjective in one form. */
export function conjugateAdjective(adj: ConjugationAdjective, form: AdjectiveFormKey): Conjugation {
  return adj.class === 'i' ? iAdjective(adj.adjective, form) : naAdjective(adj.adjective, form);
}

function iAdjective(text: string, form: AdjectiveFormKey): Conjugation {
  const ii = II.exec(text);
  // いい conjugates from よい; 良[い]い keeps its kanji with the reading よ.
  const stem = ii ? (ii[1] ?? '') + (ii[2] === 'いい' ? 'よ' : '良[よ]') : text.slice(0, -1);
  const nai = NAI.test(text);
  const r = (variants: Variant[], hints: Hint[] = []) => result(form, variants, ii ? 'ii' : null, hints);
  // さ before そう after よ and な (よさそう, なさそう), before すぎる after な only
  // (なさすぎる, but よすぎる).
  const sa = (suffix: string, after: boolean) => {
    const exception: Exception | null = ii ? 'ii' : nai ? 'nai' : null;
    return result(form, [v(stem, (after ? 'さ' : '') + suffix)], exception);
  };
  switch (form) {
    case 'adj_polite':
      return result(form, [v(text, 'です')]);
    case 'adj_polite_negative':
      return r([v(stem, 'くないです'), v(stem, 'くありません')]);
    case 'adj_polite_past':
      return r([v(stem, 'かったです')], [{ variant: v(text, 'でした'), hint: 'ideshita' }]);
    case 'adj_polite_past_negative':
      return r([v(stem, 'くなかったです'), v(stem, 'くありませんでした')]);
    case 'adj_negative':
      return r([v(stem, 'くない')]);
    case 'adj_past':
      return r([v(stem, 'かった')]);
    case 'adj_past_negative':
      return r([v(stem, 'くなかった')]);
    case 'adj_te':
      return r([v(stem, 'くて')]);
    case 'adj_attributive':
      return result(form, [v(text, '')]);
    case 'adj_adverb':
      return r([v(stem, 'く')]);
    case 'adj_nakute':
      return r([v(stem, 'くなくて')]);
    case 'adj_ba':
      return r([v(stem, 'ければ')]);
    case 'adj_tara':
      return r([v(stem, 'かったら')]);
    case 'adj_sou':
      return sa('そう', ii !== null || nai);
    case 'adj_sugiru':
      return sa('すぎる', nai);
    case 'adj_sa':
      return r([v(stem, 'さ')]);
  }
}

function naAdjective(text: string, form: AdjectiveFormKey): Conjugation {
  const r = (...suffixes: string[]) => result(form, suffixes.map((s) => v(text, s)));
  // じゃ first: it's what learners say; では counts too.
  const neg = (rest: string) => r(`じゃ${rest}`, `では${rest}`);
  switch (form) {
    case 'adj_polite':
      return r('です');
    case 'adj_polite_negative':
      return r('じゃないです', 'じゃありません', 'ではないです', 'ではありません');
    case 'adj_polite_past':
      return r('でした');
    case 'adj_polite_past_negative':
      return r('じゃなかったです', 'じゃありませんでした', 'ではなかったです', 'ではありませんでした');
    case 'adj_negative':
      return neg('ない');
    case 'adj_past':
      return r('だった');
    case 'adj_past_negative':
      return neg('なかった');
    case 'adj_te':
      return r('で');
    case 'adj_attributive':
      return ONAJI.test(text) ? result(form, [v(text, '')], 'onaji') : r('な');
    case 'adj_adverb':
      return r('に');
    case 'adj_nakute':
      return neg('なくて');
    case 'adj_ba':
      return r('なら', 'ならば');
    case 'adj_tara':
      return r('だったら');
    case 'adj_sou':
      return r('そう');
    case 'adj_sugiru':
      return r('すぎる');
    case 'adj_sa':
      return r('さ');
  }
}
