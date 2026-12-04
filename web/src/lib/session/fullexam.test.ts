import { describe, expect, it } from 'vitest';
import type { Exam, Result, Section } from '../repository';
import { assembleExam, scoreExam, shortSections } from './fullexam';
import { seededRng } from './random';
import { buildUnits } from './select';
import { choice, group, set } from './test-fixtures';

const exam: Exam = {
  id: 'n4.yaml',
  schema: 1,
  title: { en: 'Test' },
  level: 'N4',
  audioPlays: 1,
  parts: [
    { id: 'one', title: { en: 'One' }, minutes: 10, questions: [{ section: 'vocabulary', count: 2 }, { section: 'grammar', count: 5 }] },
    { id: 'two', title: { en: 'Two' }, minutes: 5, questions: [{ section: 'listening', count: 2 }] },
  ],
  scoring: {
    passTotal: 50,
    sections: [
      { id: 'language', title: { en: 'Language' }, sections: ['vocabulary', 'grammar', 'reading'], max: 60, pass: 20 },
      { id: 'listening', title: { en: 'Listening' }, sections: ['listening'], max: 40, pass: 10 },
    ],
  },
};

const library = [
  set(
    'a.yaml',
    [
      choice('v1', 'vocabulary'),
      choice('v2', 'vocabulary'),
      choice('v3', 'vocabulary'),
      { ...choice('v5', 'vocabulary'), level: 'N5' },
      choice('g1'),
      choice('g2'),
    ],
    [group('lg', 'listening', [choice('l1', 'listening'), choice('l2', 'listening'), choice('l3', 'listening')])],
  ),
];

describe('assembleExam', () => {
  it('draws every part and section in file order, from the exam level only', () => {
    const draws = assembleExam(buildUnits(library), exam, new Map(), seededRng(1));
    expect(draws.map((d) => d.part.id)).toEqual(['one', 'two']);
    expect(draws[0]?.sections.map((s) => s.section)).toEqual(['vocabulary', 'grammar']);
    const vocab = draws[0]?.sections[0];
    expect(vocab).toMatchObject({ wanted: 2, available: 3, by: 'questions' });
    expect(vocab?.units.flatMap((u) => u.questions.map((q) => q.id)).every((id) => id !== 'v5')).toBe(true);
    // Groups stay whole, even past the count.
    expect(draws[1]?.sections[0]?.units.flatMap((u) => u.questions.map((q) => q.id))).toEqual(['l1', 'l2', 'l3']);
  });

  it('reports sections with too little material', () => {
    const draws = assembleExam(buildUnits(library), exam, new Map(), seededRng(2));
    expect(shortSections(draws).map((s) => [s.section, s.available, s.wanted])).toEqual([['grammar', 2, 5]]);
  });
});

function results(spec: Partial<Record<Section, Result[]>>): { section: Section; result: Result }[] {
  return Object.entries(spec).flatMap(([section, list]) => (list ?? []).map((result) => ({ section: section as Section, result })));
}

describe('scoreExam', () => {
  it('scores share correct × max per scoring section, rounded down', () => {
    const score = scoreExam(
      exam,
      results({ vocabulary: ['correct', 'correct', 'wrong'], grammar: ['correct', 'unknown', 'unanswered'], listening: ['correct', 'wrong'] }),
    );
    // language: 3 of 6 → 30; listening: 1 of 2 → 20
    expect(score.sections.map((s) => [s.scoring.id, s.correct, s.total, s.points, s.passed])).toEqual([
      ['language', 3, 6, 30, true],
      ['listening', 1, 2, 20, true],
    ]);
    expect(score).toMatchObject({ points: 50, max: 100, passTotal: 50, passed: true });
  });

  it('counts open questions as 0 points', () => {
    const answered = scoreExam(exam, results({ vocabulary: ['correct'], listening: ['correct'] }));
    const withOpen = scoreExam(exam, results({ vocabulary: ['correct', 'unanswered', 'unanswered'], listening: ['correct'] }));
    expect(answered.sections[0]?.points).toBe(60);
    expect(withOpen.sections[0]?.points).toBe(20);
  });

  it('fails when one scoring section misses its pass mark, whatever the total', () => {
    const score = scoreExam(exam, results({ vocabulary: ['correct', 'correct'], listening: ['wrong', 'wrong', 'wrong', 'correct'] }));
    // language 60, listening 10 → total 70 ≥ 50, listening 10 ≥ 10 → pass
    expect(score.passed).toBe(true);
    const failing = scoreExam(exam, results({ vocabulary: ['correct', 'correct'], listening: ['wrong', 'wrong', 'wrong', 'wrong', 'correct'] }));
    // listening 1/5 × 40 = 8 < 10
    expect(failing.sections[1]?.passed).toBe(false);
    expect(failing.points).toBeGreaterThanOrEqual(50);
    expect(failing.passed).toBe(false);
  });

  it('fails below the total pass mark', () => {
    const score = scoreExam(exam, results({ vocabulary: ['correct', 'wrong', 'wrong'], listening: ['correct', 'wrong', 'wrong'] }));
    // language 20, listening 13 → 33 < 50
    expect(score.sections.every((s) => s.passed)).toBe(true);
    expect(score.passed).toBe(false);
  });

  it('gives 0 points to a scoring section without questions', () => {
    const score = scoreExam(exam, results({ vocabulary: ['correct'] }));
    expect(score.sections[1]).toMatchObject({ total: 0, points: 0, passed: false });
  });
});
