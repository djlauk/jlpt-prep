// Full exam: assembly from an exam structure and the estimated score
// (SPEC section 10, docs/exam-format.md). Pure functions.
import type { Exam, ExamPart, Result, ScoringSection, Section } from '../repository';
import type { Rng } from './random';
import { drawSection, type SectionDraw, type Unit } from './select';

export interface PartDraw {
  part: ExamPart;
  /** In the part's section order. */
  sections: SectionDraw[];
}

/**
 * Draws every part: per section, as many questions as the exam asks for,
 * from the exam's level, least seen first. Groups stay whole.
 */
export function assembleExam(units: readonly Unit[], exam: Exam, seen: ReadonlyMap<string, number>, rng: Rng): PartDraw[] {
  return exam.parts.map((part) => ({
    part,
    sections: part.questions.map((q) => drawSection(units, q.section, q.count, 'questions', exam.level, seen, rng)),
  }));
}

/** Sections whose material is short of what the exam asks for. */
export function shortSections(draws: readonly PartDraw[]): SectionDraw[] {
  return draws.flatMap((d) => d.sections).filter((s) => s.available < s.wanted);
}

export interface ScoredSection {
  scoring: ScoringSection;
  correct: number;
  /** Drawn questions of the scoring section; unknown and unanswered included. */
  total: number;
  /** Estimated points: share correct × max, rounded down. */
  points: number;
  passed: boolean;
}

export interface ExamScore {
  sections: ScoredSection[];
  points: number;
  max: number;
  passTotal: number;
  /** Every scoring section and the total reach their pass marks. */
  passed: boolean;
}

/**
 * Estimated points per scoring section. Unlike progress statistics, open
 * questions count as 0 points, like in the real test (SPEC section 11).
 */
export function scoreExam(exam: Exam, results: readonly { section: Section; result: Result }[]): ExamScore {
  const sections = exam.scoring.sections.map((scoring) => {
    const mine = results.filter((r) => scoring.sections.includes(r.section));
    const correct = mine.filter((r) => r.result === 'correct').length;
    const total = mine.length;
    const points = total === 0 ? 0 : Math.floor((correct / total) * scoring.max);
    return { scoring, correct, total, points, passed: points >= scoring.pass };
  });
  const points = sections.reduce((n, s) => n + s.points, 0);
  const max = sections.reduce((n, s) => n + s.scoring.max, 0);
  const passTotal = exam.scoring.passTotal;
  return { sections, points, max, passTotal, passed: points >= passTotal && sections.every((s) => s.passed) };
}
