import type { AnswerEvent, Group, MiniExamSetup, Question, QuestionSet, Section } from '../repository';
import { shuffle, type Rng } from './random';

/** A drawable unit: a whole group or a single question. */
export interface Unit {
  /** Group ID or question ID. */
  id: string;
  set: QuestionSet;
  group: Group | null;
  section: Section;
  level: string;
  /** In file order. */
  questions: Question[];
}

export function buildUnits(sets: readonly QuestionSet[]): Unit[] {
  const units: Unit[] = [];
  for (const set of sets) {
    for (const q of set.questions) {
      units.push({ id: q.id, set, group: null, section: q.section, level: q.level, questions: [q] });
    }
    for (const g of set.groups) {
      units.push({ id: g.id, set, group: g, section: g.section, level: g.level, questions: g.questions });
    }
  }
  return units;
}

export interface UnitFilter {
  section: Section;
  /** null: all levels. */
  level: string | null;
}

export function filterUnits(units: readonly Unit[], f: UnitFilter): Unit[] {
  return units.filter((u) => u.section === f.section && (f.level === null || u.level === f.level));
}

/** Levels present in units, in JLPT order (N5 first). */
export function levelsOf(units: readonly Unit[]): string[] {
  const present = new Set(units.map((u) => u.level));
  return ['N5', 'N4', 'N3', 'N2', 'N1'].filter((l) => present.has(l));
}

/** How often each question was answered. unanswered does not count as seen. */
export function seenCounts(events: readonly AnswerEvent[]): Map<string, number> {
  const counts = new Map<string, number>();
  for (const e of events) {
    if (e.result !== 'unanswered') counts.set(e.question, (counts.get(e.question) ?? 0) + 1);
  }
  return counts;
}

/** What a count means: questions, or units (a group or a single question). */
export type CountBy = 'questions' | 'units';

/** Mini exam: reading and listening count passages and pieces, the rest questions. */
export const EXAM_COUNT_BY: Readonly<Record<Section, CountBy>> = {
  vocabulary: 'questions',
  grammar: 'questions',
  reading: 'units',
  listening: 'units',
};

/** Size of a pool in the given measure. */
export function poolSize(units: readonly Unit[], by: CountBy): number {
  return by === 'units' ? units.length : units.reduce((n, u) => n + u.questions.length, 0);
}

/**
 * Draws units at random until at least count questions (or units) are selected.
 * Units seen least often come first, so nothing repeats before every unit
 * has been seen once more (a full round). A unit's seen count is the
 * minimum over its questions, so a partly seen group counts as unseen.
 * Groups are always whole and may push the total above count.
 */
export function selectUnits(
  units: readonly Unit[],
  seen: ReadonlyMap<string, number>,
  count: number,
  rng: Rng,
  by: CountBy = 'questions',
): Unit[] {
  const tiers = new Map<number, Unit[]>();
  for (const u of units) {
    const n = Math.min(...u.questions.map((q) => seen.get(q.id) ?? 0));
    tiers.set(n, [...(tiers.get(n) ?? []), u]);
  }
  const picked: Unit[] = [];
  let total = 0;
  for (const n of [...tiers.keys()].sort((a, b) => a - b)) {
    for (const u of shuffle(tiers.get(n) ?? [], rng)) {
      if (total >= count) return picked;
      picked.push(u);
      total += by === 'units' ? 1 : u.questions.length;
    }
  }
  return picked;
}

/** The draw for one section of an exam. */
export interface SectionDraw {
  section: Section;
  by: CountBy;
  /** Requested count. */
  wanted: number;
  /** What the pool holds, in the same measure. */
  available: number;
  /** Drawn units, shuffled. */
  units: Unit[];
}

/**
 * Mini exam selection: per section in the setup's order, as many units as
 * requested (least seen first, like a sprint), shuffled within the section.
 * Sections with a count of 0 are left out. A section with too little
 * material gives what it has.
 */
export function selectExam(
  units: readonly Unit[],
  setup: MiniExamSetup,
  level: string | null,
  seen: ReadonlyMap<string, number>,
  rng: Rng,
): SectionDraw[] {
  return setup.order
    .filter((section) => setup[section] > 0)
    .map((section) => drawSection(units, section, setup[section], EXAM_COUNT_BY[section], level, seen, rng));
}

/** Draws one section of an exam: least seen first, shuffled. */
export function drawSection(
  units: readonly Unit[],
  section: Section,
  wanted: number,
  by: CountBy,
  level: string | null,
  seen: ReadonlyMap<string, number>,
  rng: Rng,
): SectionDraw {
  const pool = filterUnits(units, { section, level });
  return {
    section,
    by,
    wanted,
    available: poolSize(pool, by),
    units: shuffle(selectUnits(pool, seen, wanted, rng, by), rng),
  };
}
