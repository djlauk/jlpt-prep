/**
 * Drill selection: pairs of word (verb or adjective) and form, least seen
 * first, at random within the same count (SPEC section 10, "Conjugation
 * drill").
 */

import type { AdjectiveList, ConjugationEvent, VerbList } from '../repository/types';
import { shuffle, type Rng } from '../session/random';
import { adjectiveFormApplies } from './adjective';
import type { AdjectiveFormKey, FormKey, VerbFormKey } from './forms';
import { adjectiveWord, verbWord, type DrillWord } from './word';

export interface DrillItem {
  word: DrillWord;
  /** List file name. */
  list: string;
  /** The list's default language, for the meaning. */
  language: string;
  form: FormKey;
}

export interface DrillFilter {
  /** Verb levels to include. */
  levels: readonly string[];
  forms: readonly VerbFormKey[];
  adjectiveLevels: readonly string[];
  adjectiveForms: readonly AdjectiveFormKey[];
}

/**
 * All word and form pairs matching the filter, verbs first. Skipped forms
 * are left out, and so is "before a noun" for い-adjectives.
 */
export function drillPool(verbs: readonly VerbList[], adjectives: readonly AdjectiveList[], f: DrillFilter): DrillItem[] {
  const out: DrillItem[] = [];
  const add = (word: DrillWord, list: VerbList | AdjectiveList, levels: readonly string[], forms: readonly FormKey[]) => {
    if (!levels.includes(word.level)) return;
    for (const form of forms) {
      if (!word.skip.includes(form)) out.push({ word, list: list.id, language: list.defaultLanguage, form });
    }
  };
  for (const list of verbs) for (const v of list.verbs) add(verbWord(v), list, f.levels, f.forms);
  for (const list of adjectives) {
    for (const a of list.adjectives) {
      add(adjectiveWord(a), list, f.adjectiveLevels, f.adjectiveForms.filter((form) => adjectiveFormApplies(a.class, form)));
    }
  }
  return out;
}

export const pairKey = (wordId: string, form: string): string => `${wordId} ${form}`;

/** How often each word and form pair was answered. unanswered does not count. */
export function drillSeen(events: readonly ConjugationEvent[]): Map<string, number> {
  const seen = new Map<string, number>();
  for (const e of events) {
    if (e.result === 'unanswered') continue;
    const k = pairKey(e.question, e.form);
    seen.set(k, (seen.get(k) ?? 0) + 1);
  }
  return seen;
}

/** Up to count pairs, least seen first, in random order. */
export function selectDrill(pool: readonly DrillItem[], seen: ReadonlyMap<string, number>, count: number, rng: Rng): DrillItem[] {
  const count0 = (it: DrillItem) => seen.get(pairKey(it.word.id, it.form)) ?? 0;
  const ordered = shuffle(pool, rng).sort((a, b) => count0(a) - count0(b)); // sort is stable
  return shuffle(ordered.slice(0, Math.max(0, count)), rng);
}
