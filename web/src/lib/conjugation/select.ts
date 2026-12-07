/**
 * Drill selection: pairs of verb and form, least seen first, at random
 * within the same count (SPEC section 10, "Conjugation drill").
 */

import type { ConjugationEvent, Verb, VerbList } from '../repository/types';
import { shuffle, type Rng } from '../session/random';
import { isVerbFormKey, type FormKey, type VerbFormKey } from './forms';

export interface DrillItem {
  verb: Verb;
  /** Verb list file name. */
  list: string;
  /** The list's default language, for the meaning. */
  language: string;
  form: VerbFormKey;
}

export interface DrillFilter {
  /** Verb levels to include. */
  levels: readonly string[];
  forms: readonly FormKey[];
}

/** All verb and form pairs matching the filter; skipped forms are left out. */
export function drillPool(lists: readonly VerbList[], f: DrillFilter): DrillItem[] {
  const out: DrillItem[] = [];
  for (const list of lists) {
    for (const verb of list.verbs) {
      if (!f.levels.includes(verb.level)) continue;
      for (const form of f.forms) {
        if (isVerbFormKey(form) && !verb.skip.includes(form)) out.push({ verb, list: list.id, language: list.defaultLanguage, form });
      }
    }
  }
  return out;
}

export const pairKey = (verbId: string, form: string): string => `${verbId} ${form}`;

/** How often each verb and form pair was answered. unanswered does not count. */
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
  const count0 = (it: DrillItem) => seen.get(pairKey(it.verb.id, it.form)) ?? 0;
  const ordered = shuffle(pool, rng).sort((a, b) => count0(a) - count0(b)); // sort is stable
  return shuffle(ordered.slice(0, Math.max(0, count)), rng);
}
