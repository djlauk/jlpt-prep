/**
 * Conjugation drill statistics, computed from raw events (SPEC section 12).
 * Kept apart from the section statistics: conjugation events never count
 * for a JLPT section.
 */

import { FORMS, type FormKey } from '../conjugation/forms';
import type { ConjugationEvent, Verb, VerbList } from '../repository/types';
import { MIN_ANSWERS, questionState, type CountedResult, type Tally } from './stats';

type Counted = ConjugationEvent & { result: CountedResult };

function isCounted(e: ConjugationEvent): e is Counted {
  return e.result !== 'unanswered';
}

function tally(events: readonly Counted[]): Tally {
  const t: Tally = { correct: 0, wrong: 0, unknown: 0, total: 0 };
  for (const e of events) {
    t[e.result]++;
    t.total++;
  }
  return t;
}

export interface FormStats {
  form: FormKey;
  /** The last windowSize answers of this form: the main value. */
  window: Tally;
  overall: Tally;
}

export interface ConjugationStats {
  window: Tally;
  overall: Tally;
  /** Forms with at least one answer, in drill order. */
  forms: FormStats[];
}

/** events: oldest first. */
export function conjugationStats(events: readonly ConjugationEvent[], windowSize: number): ConjugationStats {
  const counted = events.filter(isCounted);
  const forms: FormStats[] = [];
  for (const { key } of FORMS) {
    const of = counted.filter((e) => e.form === key);
    if (of.length > 0) forms.push({ form: key, window: tally(of.slice(-windowSize)), overall: tally(of) });
  }
  return { window: tally(counted.slice(-windowSize)), overall: tally(counted), forms };
}

/** Forms with a rate (at least MIN_ANSWERS), lowest share correct first. */
export function weakForms(stats: ConjugationStats, limit = 5): FormStats[] {
  return stats.forms
    .filter((f) => f.window.total >= MIN_ANSWERS)
    .sort((a, b) => a.window.correct / a.window.total - b.window.correct / b.window.total)
    .slice(0, limit);
}

export interface WeakVerb {
  verb: Verb;
  /** Results of the last answers, oldest first (up to 5). */
  recent: CountedResult[];
  /** Forms answered wrong or unknown last time they were asked. */
  missed: FormKey[];
}

/**
 * Verbs not solid yet (same rule as questions: the last three answers
 * correct), latest answered first. Verbs no longer in any list are left out.
 * events: oldest first.
 */
export function weakVerbs(events: readonly ConjugationEvent[], lists: readonly VerbList[], limit = 10): WeakVerb[] {
  const known = new Map<string, Verb>();
  for (const l of lists) for (const v of l.verbs) known.set(v.id, v);
  const byVerb = new Map<string, Counted[]>();
  for (const e of events) {
    if (!isCounted(e) || !known.has(e.question)) continue;
    const list = byVerb.get(e.question) ?? [];
    list.push(e);
    byVerb.set(e.question, list);
  }
  const out: (WeakVerb & { last: number })[] = [];
  for (const [id, list] of byVerb) {
    const results = list.map((e) => e.result);
    if (questionState(results) === 'solid') continue;
    const lastByForm = new Map<FormKey, CountedResult>();
    for (const e of list) lastByForm.set(e.form, e.result);
    const missed = FORMS.map((f) => f.key).filter((k) => {
      const r = lastByForm.get(k);
      return r !== undefined && r !== 'correct';
    });
    const verb = known.get(id);
    if (verb) out.push({ verb, recent: results.slice(-5), missed, last: Date.parse(list[list.length - 1]?.ts ?? '') || 0 });
  }
  return out
    .sort((a, b) => b.last - a.last)
    .slice(0, limit)
    .map(({ verb, recent, missed }) => ({ verb, recent, missed }));
}
