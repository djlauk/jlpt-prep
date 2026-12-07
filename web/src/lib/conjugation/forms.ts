/**
 * Conjugation forms of the drill, in drill order. The keys are listed in
 * docs/verb-format.md and docs/adjective-format.md, and in VerbForms and
 * AdjectiveForms (internal/content); tests on both sides compare with those
 * tables. Adjective keys start with adj_.
 */

export const VERB_FORM_KEYS = [
  'masu',
  'masen',
  'mashita',
  'masen_deshita',
  'nai',
  'ta',
  'nakatta',
  'te',
  'tai',
  'mashou',
  'potential',
  'volitional',
  'imperative',
  'ba',
  'tara',
  'passive',
  'causative',
  'causative_passive',
  'naide',
  'nakute',
] as const;

export const ADJECTIVE_FORM_KEYS = [
  'adj_polite',
  'adj_polite_negative',
  'adj_polite_past',
  'adj_polite_past_negative',
  'adj_negative',
  'adj_past',
  'adj_past_negative',
  'adj_te',
  'adj_attributive',
  'adj_adverb',
  'adj_nakute',
  'adj_ba',
  'adj_tara',
  'adj_sou',
  'adj_sugiru',
  'adj_sa',
] as const;

export type VerbFormKey = (typeof VERB_FORM_KEYS)[number];
export type AdjectiveFormKey = (typeof ADJECTIVE_FORM_KEYS)[number];
export type FormKey = VerbFormKey | AdjectiveFormKey;

export type WordKind = 'verb' | 'adjective';

export type FormLevel = 'N5' | 'N4';

export interface FormInfo<K extends FormKey = FormKey> {
  key: K;
  kind: WordKind;
  level: FormLevel;
  /** Ending pattern, e.g. 〜ます; for several classes joined by ・. Language-neutral. */
  pattern: string;
}

const PATTERNS: Record<FormKey, string> = {
  masu: '〜ます',
  masen: '〜ません',
  mashita: '〜ました',
  masen_deshita: '〜ませんでした',
  nai: '〜ない',
  ta: '〜た',
  nakatta: '〜なかった',
  te: '〜て',
  tai: '〜たい',
  mashou: '〜ましょう',
  potential: '〜える・〜られる',
  volitional: '〜おう・〜よう',
  imperative: '〜え・〜ろ',
  ba: '〜えば・〜れば',
  tara: '〜たら',
  passive: '〜あれる・〜られる',
  causative: '〜あせる・〜させる',
  causative_passive: '〜あせられる・〜させられる',
  naide: '〜ないで',
  nakute: '〜なくて',
  adj_polite: '〜いです・〜です',
  adj_polite_negative: '〜くないです・〜じゃないです',
  adj_polite_past: '〜かったです・〜でした',
  adj_polite_past_negative: '〜くなかったです・〜じゃなかったです',
  adj_negative: '〜くない・〜じゃない',
  adj_past: '〜かった・〜だった',
  adj_past_negative: '〜くなかった・〜じゃなかった',
  adj_te: '〜くて・〜で',
  adj_attributive: '〜な',
  adj_adverb: '〜く・〜に',
  adj_nakute: '〜くなくて・〜じゃなくて',
  adj_ba: '〜ければ・〜なら',
  adj_tara: '〜かったら・〜だったら',
  adj_sou: '〜そう',
  adj_sugiru: '〜すぎる',
  adj_sa: '〜さ',
};

/** The first N4 form of each kind; the forms before it are N5. */
const N4_FROM: Record<WordKind, FormKey> = { verb: 'potential', adjective: 'adj_nakute' };

function infos<K extends FormKey>(kind: WordKind, keys: readonly K[]): FormInfo<K>[] {
  const n4 = keys.findIndex((k) => k === N4_FROM[kind]);
  return keys.map((key, i) => ({ key, kind, level: i < n4 ? 'N5' : 'N4', pattern: PATTERNS[key] }));
}

export const VERB_FORMS: readonly FormInfo<VerbFormKey>[] = infos('verb', VERB_FORM_KEYS);
export const ADJECTIVE_FORMS: readonly FormInfo<AdjectiveFormKey>[] = infos('adjective', ADJECTIVE_FORM_KEYS);
/** All forms: verbs first. */
export const FORMS: readonly FormInfo[] = [...VERB_FORMS, ...ADJECTIVE_FORMS];

export function isVerbFormKey(s: string): s is VerbFormKey {
  return (VERB_FORM_KEYS as readonly string[]).includes(s);
}

export function isAdjectiveFormKey(s: string): s is AdjectiveFormKey {
  return (ADJECTIVE_FORM_KEYS as readonly string[]).includes(s);
}

export function isFormKey(s: string): s is FormKey {
  return isVerbFormKey(s) || isAdjectiveFormKey(s);
}
