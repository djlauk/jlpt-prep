/**
 * Verb conjugation rules. Verbs are given in furigana notation (食[た]べる);
 * results are too, so the kanji spelling and the kana reading both follow
 * from one string. Classes and exceptions: docs/verb-format.md.
 */

import { furiganaReading } from '../furigana/parse';
import type { FormKey, VerbFormKey } from './forms';

export type VerbClass = 'ichidan' | 'godan' | 'suru' | 'kuru';

export interface ConjugationVerb {
  verb: string;
  class: VerbClass;
}

/** One correct answer, split where the ending starts (書か + ない). */
export interface Variant {
  stem: string;
  suffix: string;
}

/** Irregularities worth pointing out after an answer (verbs, then adjectives). */
export type Exception = 'suru' | 'kuru' | 'iku' | 'aru' | 'honorific' | 'kureru' | 'ii' | 'nai' | 'onaji';

/**
 * A plausible wrong answer with an explanation: the potential without ら
 * (食べれる), the polite past of an い-adjective as 〜いでした (高いでした).
 */
export interface Hint {
  variant: Variant;
  hint: 'ranuki' | 'ideshita';
}

export interface Conjugation {
  form: FormKey;
  /** All accepted answers; the first is the one shown. */
  variants: Variant[];
  /** Set when this form of this verb does not follow the class's rule. */
  exception: Exception | null;
  hints: Hint[];
}

type Row = 'a' | 'i' | 'e' | 'o';

const GODAN_ROWS: Record<string, Record<Row, string>> = {
  う: { a: 'わ', i: 'い', e: 'え', o: 'お' },
  く: { a: 'か', i: 'き', e: 'け', o: 'こ' },
  ぐ: { a: 'が', i: 'ぎ', e: 'げ', o: 'ご' },
  す: { a: 'さ', i: 'し', e: 'せ', o: 'そ' },
  つ: { a: 'た', i: 'ち', e: 'て', o: 'と' },
  ぬ: { a: 'な', i: 'に', e: 'ね', o: 'の' },
  ぶ: { a: 'ば', i: 'び', e: 'べ', o: 'ぼ' },
  む: { a: 'ま', i: 'み', e: 'め', o: 'も' },
  る: { a: 'ら', i: 'り', e: 'れ', o: 'ろ' },
};

/** て-form ending per godan ending; た-form swaps て→た, で→だ. */
const GODAN_TE: Record<string, string> = {
  う: 'って',
  つ: 'って',
  る: 'って',
  む: 'んで',
  ぶ: 'んで',
  ぬ: 'んで',
  く: 'いて',
  ぐ: 'いで',
  す: 'して',
};

const HONORIFIC = ['くださる', 'いらっしゃる', 'おっしゃる', 'なさる', 'ござる'];

/** The past from a て-form ending: て→た, で→だ. */
function past(te: string): string {
  return te.slice(0, -1) + (te.endsWith('で') ? 'だ' : 'た');
}

export const v = (stem: string, suffix: string): Variant => ({ stem, suffix });

/** Text of a variant in furigana notation. */
export function variantText(x: Variant): string {
  return x.stem + x.suffix;
}

/**
 * Builds all accepted answers of a verb in one form. The verb must be valid
 * for its class (the server checks this on load).
 */
export function conjugate(verb: ConjugationVerb, form: VerbFormKey): Conjugation {
  switch (verb.class) {
    case 'ichidan':
      return ichidan(verb.verb, form);
    case 'godan':
      return godan(verb.verb, form);
    case 'suru':
      return suru(verb.verb, form);
    case 'kuru':
      return kuru(verb.verb, form);
  }
}

/** Endings after the stem (the masu-stem for godan) shared by all classes. */
function common(form: VerbFormKey): string | null {
  switch (form) {
    case 'masu':
      return 'ます';
    case 'masen':
      return 'ません';
    case 'mashita':
      return 'ました';
    case 'masen_deshita':
      return 'ませんでした';
    case 'tai':
      return 'たい';
    case 'mashou':
      return 'ましょう';
    default:
      return null;
  }
}

export function result(form: FormKey, variants: Variant[], exception: Exception | null = null, hints: Hint[] = []): Conjugation {
  return { form, variants, exception, hints };
}

function ichidan(verb: string, form: VerbFormKey): Conjugation {
  const stem = verb.slice(0, -1); // drop る
  const kureru = /^(くれる|呉\[く\]れる)$/u.test(verb);
  const c = common(form);
  if (c) return result(form, [v(stem, c)]);
  switch (form) {
    case 'nai':
      return result(form, [v(stem, 'ない')]);
    case 'ta':
      return result(form, [v(stem, 'た')]);
    case 'nakatta':
      return result(form, [v(stem, 'なかった')]);
    case 'te':
      return result(form, [v(stem, 'て')]);
    case 'potential':
      return result(form, [v(stem, 'られる')], null, [{ variant: v(stem, 'れる'), hint: 'ranuki' }]);
    case 'volitional':
      return result(form, [v(stem, 'よう')]);
    case 'imperative':
      return kureru ? result(form, [v(stem, '')], 'kureru') : result(form, [v(stem, 'ろ')]);
    case 'ba':
      return result(form, [v(stem, 'れば')]);
    case 'tara':
      return result(form, [v(stem, 'たら')]);
    case 'passive':
      return result(form, [v(stem, 'られる')]);
    case 'causative':
      return result(form, [v(stem, 'させる')]);
    case 'causative_passive':
      return result(form, [v(stem, 'させられる')]);
    case 'naide':
      return result(form, [v(stem, 'ないで')]);
    case 'nakute':
      return result(form, [v(stem, 'なくて')]);
    default:
      throw new Error(`unhandled form ${form}`);
  }
}

function isIku(verb: string): boolean {
  return /(行\[[いゆ]\]く|^いく|^ゆく|[てで]いく|[てで]ゆく)$/u.test(verb);
}

function isAru(verb: string): boolean {
  return /^(ある|有\[あ\]る|在\[あ\]る)$/u.test(verb);
}

function godan(verb: string, form: VerbFormKey): Conjugation {
  const end = verb.slice(-1);
  const base = verb.slice(0, -1);
  const row = GODAN_ROWS[end];
  const teEnd = GODAN_TE[end];
  if (!row || !teEnd) throw new Error(`not a godan verb: ${verb}`);
  const iku = isIku(verb);
  const aru = isAru(verb);
  const reading = furiganaReading(verb);
  const honorific = HONORIFIC.some((h) => reading.endsWith(h));
  const te = iku ? 'って' : teEnd;
  const a = base + row.a;
  const i = base + row.i;
  const e = base + row.e;

  const c = common(form);
  if (c) {
    // くださる → くださいます; tai keeps the regular stem (なさりたい).
    if (honorific && form !== 'tai') return result(form, [v(base + 'い', c)], 'honorific');
    return result(form, [v(i, c)]);
  }
  switch (form) {
    case 'nai':
      return aru ? result(form, [v('', 'ない')], 'aru') : result(form, [v(a, 'ない')]);
    case 'nakatta':
      return aru ? result(form, [v('', 'なかった')], 'aru') : result(form, [v(a, 'なかった')]);
    case 'naide':
      return aru ? result(form, [v('', 'ないで')], 'aru') : result(form, [v(a, 'ないで')]);
    case 'nakute':
      return aru ? result(form, [v('', 'なくて')], 'aru') : result(form, [v(a, 'なくて')]);
    case 'te':
      return result(form, [v(base, te)], iku ? 'iku' : null);
    case 'ta':
      return result(form, [v(base, past(te))], iku ? 'iku' : null);
    case 'tara':
      return result(form, [v(base, past(te) + 'ら')], iku ? 'iku' : null);
    case 'potential':
      return result(form, [v(e, 'る')]);
    case 'volitional':
      return result(form, [v(base + row.o, 'う')]);
    case 'imperative':
      if (honorific) return result(form, [v(base, 'い')], 'honorific');
      return result(form, [v(base, row.e)]);
    case 'ba':
      return result(form, [v(e, 'ば')]);
    case 'passive':
      return result(form, [v(a, 'れる')]);
    case 'causative':
      return result(form, [v(a, 'せる')]);
    case 'causative_passive': {
      const variants = [v(a, 'せられる')];
      if (end !== 'す') variants.push(v(a, 'される'));
      return result(form, variants);
    }
    default:
      throw new Error(`unhandled form ${form}`);
  }
}

function suru(verb: string, form: VerbFormKey): Conjugation {
  const p = verb.slice(0, -2); // drop する
  const c = common(form);
  const r = (suffix: string) => result(form, [v(p, suffix)], 'suru');
  if (c) return r('し' + c);
  switch (form) {
    case 'nai':
      return r('しない');
    case 'ta':
      return r('した');
    case 'nakatta':
      return r('しなかった');
    case 'te':
      return r('して');
    case 'potential':
      return r('できる');
    case 'volitional':
      return r('しよう');
    case 'imperative':
      return r('しろ');
    case 'ba':
      return r('すれば');
    case 'tara':
      return r('したら');
    case 'passive':
      return r('される');
    case 'causative':
      return r('させる');
    case 'causative_passive':
      return r('させられる');
    case 'naide':
      return r('しないで');
    case 'nakute':
      return r('しなくて');
    default:
      throw new Error(`unhandled form ${form}`);
  }
}

function kuru(verb: string, form: VerbFormKey): Conjugation {
  // 来[く]る keeps the kanji and changes its reading; くる changes the kana.
  const kanji = verb.endsWith('来[く]る');
  const p = verb.slice(0, kanji ? -'来[く]る'.length : -'くる'.length);
  const k = (reading: string) => p + (kanji ? `来[${reading}]` : reading);
  const r = (reading: string, suffix: string) => result(form, [v(k(reading), suffix)], 'kuru');
  const c = common(form);
  if (c) return r('き', c);
  switch (form) {
    case 'nai':
      return r('こ', 'ない');
    case 'ta':
      return r('き', 'た');
    case 'nakatta':
      return r('こ', 'なかった');
    case 'te':
      return r('き', 'て');
    case 'potential':
      return result(form, [v(k('こ'), 'られる')], 'kuru', [{ variant: v(k('こ'), 'れる'), hint: 'ranuki' }]);
    case 'volitional':
      return r('こ', 'よう');
    case 'imperative':
      return r('こ', 'い');
    case 'ba':
      return r('く', 'れば');
    case 'tara':
      return r('き', 'たら');
    case 'passive':
      return r('こ', 'られる');
    case 'causative':
      return r('こ', 'させる');
    case 'causative_passive':
      return r('こ', 'させられる');
    case 'naide':
      return r('こ', 'ないで');
    case 'nakute':
      return r('こ', 'なくて');
    default:
      throw new Error(`unhandled form ${form}`);
  }
}
