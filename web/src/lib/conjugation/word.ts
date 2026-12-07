/**
 * A verb or an adjective, as the drill needs it: one shape for both kinds,
 * so selection, run, and result don't care which kind they show.
 */

import type { Adjective, LangMap, Verb } from '../repository/types';
import { conjugateAdjective, type AdjectiveClass } from './adjective';
import { conjugate, type Conjugation, type VerbClass } from './conjugate';
import { isAdjectiveFormKey, isVerbFormKey, type FormKey } from './forms';

interface Common {
  id: string;
  /** Dictionary form with furigana. */
  text: string;
  level: string;
  meaning: LangMap;
  /** Forms not drilled for this word. */
  skip: readonly FormKey[];
}

export type DrillWord = (Common & { kind: 'verb'; class: VerbClass }) | (Common & { kind: 'adjective'; class: AdjectiveClass });

export function verbWord(v: Verb): DrillWord {
  return { kind: 'verb', id: v.id, text: v.verb, class: v.class, level: v.level, meaning: v.meaning, skip: v.skip };
}

export function adjectiveWord(a: Adjective): DrillWord {
  return { kind: 'adjective', id: a.id, text: a.adjective, class: a.class, level: a.level, meaning: a.meaning, skip: a.skip };
}

/** All accepted answers of a word in a form of its kind. */
export function conjugateWord(w: DrillWord, form: FormKey): Conjugation {
  if (w.kind === 'verb' && isVerbFormKey(form)) return conjugate({ verb: w.text, class: w.class }, form);
  if (w.kind === 'adjective' && isAdjectiveFormKey(form)) return conjugateAdjective({ adjective: w.text, class: w.class }, form);
  throw new Error(`form ${form} is not a ${w.kind} form`);
}
