// Progress, computed from raw answer events and the current sets. Pure
// functions: nothing is stored (SPEC §12). Rules: docs/developers.md,
// "Progress".
import type { AnswerEvent, FeedbackMode, Group, Question, QuestionSet, Result, Section, SessionMode } from '../repository';

/** A rate shows only from this many answers ("not enough data yet"). */
export const MIN_ANSWERS = 10;
/** Correct answers in a row that make a question solid. */
export const SOLID_STREAK = 3;
/** Weeks in the trend, the current one included. */
export const TREND_WEEKS = 8;

export type CountedResult = Exclude<Result, 'unanswered'>;
export type CountedEvent = AnswerEvent & { result: CountedResult };

/** unanswered never counts (SPEC §11). */
export function isCounted(e: AnswerEvent): e is CountedEvent {
  return e.result !== 'unanswered';
}

export interface EventFilter {
  /** null: all. */
  mode: SessionMode | null;
  feedback: FeedbackMode | null;
}

export const ALL_EVENTS: EventFilter = { mode: null, feedback: null };

export function filterEvents(events: readonly AnswerEvent[], f: EventFilter): AnswerEvent[] {
  return events.filter((e) => (f.mode === null || e.mode === f.mode) && (f.feedback === null || e.feedback === f.feedback));
}

/** Modes and feedback modes that occur, for the filter. */
export function filterOptions(events: readonly AnswerEvent[]): { modes: SessionMode[]; feedback: FeedbackMode[] } {
  return {
    modes: [...new Set(events.map((e) => e.mode))].sort(),
    feedback: [...new Set(events.map((e) => e.feedback))].sort(),
  };
}

function time(e: { ts: string }): number {
  const t = Date.parse(e.ts);
  return Number.isNaN(t) ? 0 : t;
}

/** Oldest first. Equal times keep file order. */
export function chronological<T extends { ts: string }>(events: readonly T[]): T[] {
  return events
    .map((e, i) => ({ e, i, t: time(e) }))
    .sort((a, b) => a.t - b.t || a.i - b.i)
    .map((x) => x.e);
}

export interface Tally {
  correct: number;
  wrong: number;
  unknown: number;
  /** correct + wrong + unknown. */
  total: number;
}

export function tally(events: readonly AnswerEvent[]): Tally {
  const t: Tally = { correct: 0, wrong: 0, unknown: 0, total: 0 };
  for (const e of events) {
    if (!isCounted(e)) continue;
    t[e.result]++;
    t.total++;
  }
  return t;
}

/** Share correct (0..1); unknown counts like wrong. null below MIN_ANSWERS. */
export function rate(t: Tally): number | null {
  return t.total >= MIN_ANSWERS ? t.correct / t.total : null;
}

export interface SectionStats {
  section: Section;
  /** The last windowSize answers: the main value. */
  window: Tally;
  /** All answers: side information. */
  overall: Tally;
}

/** events: oldest first. */
export function sectionStats(events: readonly AnswerEvent[], section: Section, windowSize: number): SectionStats {
  const counted = events.filter((e) => e.section === section && isCounted(e));
  return { section, window: tally(counted.slice(-windowSize)), overall: tally(counted) };
}

export type QuestionState = 'new' | 'shaky' | 'solid';

/**
 * State from a question's answers, oldest first (D1): nothing yet or the
 * last was "don't know": new; the last was wrong: shaky; correct: solid
 * after SOLID_STREAK in a row, else shaky.
 */
export function questionState(results: readonly CountedResult[]): QuestionState {
  const last = results.at(-1);
  if (last === undefined || last === 'unknown') return 'new';
  if (last === 'wrong') return 'shaky';
  let streak = 0;
  for (let i = results.length - 1; i >= 0 && results[i] === 'correct'; i--) streak++;
  return streak >= SOLID_STREAK ? 'solid' : 'shaky';
}

export interface QuestionProgress {
  id: string;
  state: QuestionState;
  answers: number;
  /** Up to the last 5 results, oldest first. */
  recent: CountedResult[];
  /** Time of the last answer. */
  lastTs: string;
  /** Wrong option chosen most often (1-based into the original options), or null. */
  confusedWith: { option: number; count: number } | null;
}

/** Per question, from counted events. events: oldest first. */
export function questionProgress(events: readonly AnswerEvent[]): Map<string, QuestionProgress> {
  const byId = new Map<string, CountedEvent[]>();
  for (const e of events) {
    if (!isCounted(e)) continue;
    const list = byId.get(e.question);
    if (list) list.push(e);
    else byId.set(e.question, [e]);
  }
  const out = new Map<string, QuestionProgress>();
  for (const [id, list] of byId) {
    const results = list.map((e) => e.result);
    out.set(id, {
      id,
      state: questionState(results),
      answers: list.length,
      recent: results.slice(-5),
      lastTs: list.at(-1)?.ts ?? '',
      confusedWith: confused(list),
    });
  }
  return out;
}

function confused(list: readonly CountedEvent[]): QuestionProgress['confusedWith'] {
  const counts = new Map<number, { count: number; last: number }>();
  list.forEach((e, i) => {
    const option = e.chosen?.[0];
    if (e.result !== 'wrong' || e.format !== 'choice' || option === undefined) return;
    const c = counts.get(option) ?? { count: 0, last: 0 };
    counts.set(option, { count: c.count + 1, last: i });
  });
  let best: QuestionProgress['confusedWith'] = null;
  let bestLast = -1;
  for (const [option, c] of counts) {
    if (!best || c.count > best.count || (c.count === best.count && c.last > bestLast)) {
      best = { option, count: c.count };
      bestLast = c.last;
    }
  }
  return best;
}

export interface KnownQuestion {
  question: Question;
  set: QuestionSet;
  group: Group | null;
}

/** All questions of the current sets by ID. */
export function indexQuestions(sets: readonly QuestionSet[]): Map<string, KnownQuestion> {
  const out = new Map<string, KnownQuestion>();
  for (const set of sets) {
    for (const question of set.questions) out.set(question.id, { question, set, group: null });
    for (const group of set.groups) {
      for (const question of group.questions) out.set(question.id, { question, set, group });
    }
  }
  return out;
}

export type StateCounts = Record<QuestionState, number>;

/** Current questions of a section by state; unanswered questions are new. */
export function stateCounts(
  known: ReadonlyMap<string, KnownQuestion>,
  progress: ReadonlyMap<string, QuestionProgress>,
  section: Section,
): StateCounts {
  const c: StateCounts = { new: 0, shaky: 0, solid: 0 };
  for (const k of known.values()) {
    if (k.question.section !== section) continue;
    c[progress.get(k.question.id)?.state ?? 'new']++;
  }
  return c;
}

/** Answers to questions that no longer exist (D4: still in the section values). */
export function orphanedAnswers(events: readonly AnswerEvent[], known: ReadonlyMap<string, KnownQuestion>): number {
  return events.filter((e) => isCounted(e) && !known.has(e.question)).length;
}

/** Monday 00:00 local time of the week containing d. */
export function weekStart(d: Date): Date {
  const day = (d.getDay() + 6) % 7; // Monday = 0
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() - day);
}

export interface Week {
  /** Monday 00:00 local time. */
  start: Date;
  tally: Tally;
}

/** The last TREND_WEEKS weeks up to now, oldest first. */
export function weeklyTrend(events: readonly AnswerEvent[], section: Section, now: Date, weeks = TREND_WEEKS): Week[] {
  const current = weekStart(now);
  const out: Week[] = [];
  for (let i = weeks - 1; i >= 0; i--) {
    const start = new Date(current.getFullYear(), current.getMonth(), current.getDate() - 7 * i);
    const end = new Date(start.getFullYear(), start.getMonth(), start.getDate() + 7);
    const inWeek = events.filter((e) => {
      const t = time(e);
      return e.section === section && t >= start.getTime() && t < end.getTime();
    });
    out.push({ start, tally: tally(inWeek) });
  }
  return out;
}

export interface TagStats {
  tag: string;
  /** Last windowSize answers of the tag's questions. */
  window: Tally;
}

/** Tags of a question: its own and its group's. */
function tagsOf(k: KnownQuestion): string[] {
  return [...new Set([...(k.question.tags ?? []), ...(k.group?.tags ?? [])])];
}

/**
 * Tags with a rate (at least MIN_ANSWERS answers), lowest share correct
 * first. events: oldest first.
 */
export function weakTags(
  events: readonly AnswerEvent[],
  known: ReadonlyMap<string, KnownQuestion>,
  windowSize: number,
  limit = 5,
): TagStats[] {
  const byTag = new Map<string, AnswerEvent[]>();
  for (const e of events) {
    const k = known.get(e.question);
    if (!k || !isCounted(e)) continue;
    for (const tag of tagsOf(k)) {
      const list = byTag.get(tag);
      if (list) list.push(e);
      else byTag.set(tag, [e]);
    }
  }
  const stats: { tag: string; window: Tally; rate: number }[] = [];
  for (const [tag, list] of byTag) {
    const window = tally(list.slice(-windowSize));
    const r = rate(window);
    if (r !== null) stats.push({ tag, window, rate: r });
  }
  return stats
    .sort((a, b) => a.rate - b.rate || b.window.total - a.window.total || a.tag.localeCompare(b.tag))
    .slice(0, limit)
    .map(({ tag, window }) => ({ tag, window }));
}

export interface WeakQuestion extends KnownQuestion {
  progress: QuestionProgress;
}

/** Existing questions that are shaky, or new after an answer; latest first. */
export function weakQuestions(
  progress: ReadonlyMap<string, QuestionProgress>,
  known: ReadonlyMap<string, KnownQuestion>,
  limit = 10,
): WeakQuestion[] {
  const out: WeakQuestion[] = [];
  for (const p of progress.values()) {
    const k = known.get(p.id);
    if (k && p.state !== 'solid') out.push({ ...k, progress: p });
  }
  return out.sort((a, b) => Date.parse(b.progress.lastTs) - Date.parse(a.progress.lastTs)).slice(0, limit);
}

export interface SessionSummary {
  session: string;
  mode: SessionMode;
  feedback: FeedbackMode;
  /** Time of the last answer. */
  ts: string;
  sections: Section[];
  tally: Tally;
  unanswered: number;
}

/** One entry per session, latest first. */
export function sessions(events: readonly AnswerEvent[]): SessionSummary[] {
  const byId = new Map<string, AnswerEvent[]>();
  for (const e of events) {
    const list = byId.get(e.session);
    if (list) list.push(e);
    else byId.set(e.session, [e]);
  }
  const out: SessionSummary[] = [];
  for (const [session, list] of byId) {
    const first = list[0] as AnswerEvent;
    const last = chronological(list).at(-1) as AnswerEvent;
    out.push({
      session,
      mode: first.mode,
      feedback: first.feedback,
      ts: last.ts,
      sections: [...new Set(list.map((e) => e.section))],
      tally: tally(list),
      unanswered: list.filter((e) => e.result === 'unanswered').length,
    });
  }
  return out.sort((a, b) => Date.parse(b.ts) - Date.parse(a.ts));
}
