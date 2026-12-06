/**
 * Conjugation forms of the drill, in drill order. The keys are listed in
 * docs/verb-format.md and in VerbForms (internal/content/verbs.go); tests on
 * both sides compare with that table.
 */

export const FORM_KEYS = [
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
] as const;

export type FormKey = (typeof FORM_KEYS)[number];

export type FormLevel = 'N5' | 'N4';

export interface FormInfo {
  key: FormKey;
  level: FormLevel;
  /** Ending pattern shown with the form name, e.g. 〜ます. Language-neutral. */
  pattern: string;
}

const N4_FROM = FORM_KEYS.indexOf('potential');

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
};

export const FORMS: readonly FormInfo[] = FORM_KEYS.map((key, i) => ({
  key,
  level: i < N4_FROM ? 'N5' : 'N4',
  pattern: PATTERNS[key],
}));

export function isFormKey(s: string): s is FormKey {
  return (FORM_KEYS as readonly string[]).includes(s);
}
