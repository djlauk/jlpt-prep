import { describe, expect, it } from 'vitest';
import type { AnswerEvent, Result } from '../repository';
import { seededRng } from './random';
import { buildUnits, filterUnits, levelsOf, seenCounts, selectUnits, type Unit } from './select';
import { choice, group, set } from './test-fixtures';

function event(question: string, result: Result = 'correct'): AnswerEvent {
  return {
    v: 1,
    ts: '2026-11-10T00:00:00Z',
    session: 'sess0001',
    mode: 'sprint',
    feedback: 'end',
    question,
    group: null,
    set: 'a.yaml',
    section: 'grammar',
    format: 'choice',
    result,
    ms: 0,
    chosen: result === 'correct' || result === 'wrong' ? [1] : null,
    order: [1, 2, 3, 4],
  };
}

const library = [
  set(
    'a.yaml',
    [choice('g1'), choice('g2'), choice('g3'), choice('v1', 'vocabulary'), { ...choice('g5'), level: 'N5' }],
    [group('grp', 'grammar', [choice('gq1'), choice('gq2'), choice('gq3')])],
  ),
];

const questionIds = (units: Unit[]) => units.flatMap((u) => u.questions.map((q) => q.id));

describe('buildUnits and filterUnits', () => {
  it('makes one unit per single question and per group', () => {
    const units = buildUnits(library);
    expect(units.map((u) => u.id)).toEqual(['g1', 'g2', 'g3', 'v1', 'g5', 'grp']);
    expect(units.at(-1)?.questions.map((q) => q.id)).toEqual(['gq1', 'gq2', 'gq3']);
  });

  it('filters by section and level', () => {
    const units = buildUnits(library);
    expect(filterUnits(units, { section: 'grammar', level: null }).map((u) => u.id)).toEqual(['g1', 'g2', 'g3', 'g5', 'grp']);
    expect(filterUnits(units, { section: 'grammar', level: 'N5' }).map((u) => u.id)).toEqual(['g5']);
    expect(filterUnits(units, { section: 'reading', level: null })).toEqual([]);
    expect(levelsOf(units)).toEqual(['N5', 'N4']);
  });
});

describe('seenCounts', () => {
  it('counts every result except unanswered', () => {
    const seen = seenCounts([event('a'), event('a', 'wrong'), event('b', 'unknown'), event('c', 'unanswered')]);
    expect(seen.get('a')).toBe(2);
    expect(seen.get('b')).toBe(1);
    expect(seen.has('c')).toBe(false);
  });
});

describe('selectUnits', () => {
  const grammar = filterUnits(buildUnits(library), { section: 'grammar', level: 'N4' }); // g1 g2 g3 grp(3)

  it('handles an empty pool', () => {
    expect(selectUnits([], new Map(), 10, seededRng(1))).toEqual([]);
  });

  it('draws groups completely, even past the count', () => {
    for (let seed = 0; seed < 50; seed++) {
      const ids = questionIds(selectUnits(grammar, new Map(), 2, seededRng(seed)));
      expect(ids.length).toBeGreaterThanOrEqual(2);
      const inGroup = ids.filter((id) => id.startsWith('gq'));
      expect([0, 3]).toContain(inGroup.length);
      if (inGroup.length) expect(inGroup).toEqual(['gq1', 'gq2', 'gq3']);
    }
  });

  it('stops once the count is reached', () => {
    const singles = grammar.filter((u) => !u.group);
    expect(selectUnits(singles, new Map(), 2, seededRng(3))).toHaveLength(2);
  });

  it('returns the whole pool when it is smaller than the count, without duplicates', () => {
    const ids = questionIds(selectUnits(grammar, new Map(), 100, seededRng(7)));
    expect(ids.sort()).toEqual(['g1', 'g2', 'g3', 'gq1', 'gq2', 'gq3']);
  });

  it('picks unseen units before any repeat', () => {
    const seen = seenCounts([event('g1'), event('g2'), event('gq1'), event('gq2'), event('gq3')]);
    for (let seed = 0; seed < 20; seed++) {
      const ids = questionIds(selectUnits(grammar, seen, 1, seededRng(seed)));
      expect(ids).toEqual(['g3']);
    }
  });

  it('treats a partly seen group as unseen', () => {
    const seen = seenCounts([event('g1'), event('g2'), event('g3'), event('gq1')]);
    expect(questionIds(selectUnits(grammar, seen, 1, seededRng(1)))).toEqual(['gq1', 'gq2', 'gq3']);
  });

  it('does not count unanswered as seen', () => {
    const seen = seenCounts([event('g1'), event('g2'), event('gq1'), event('gq2'), event('gq3'), event('g3', 'unanswered')]);
    expect(questionIds(selectUnits(grammar, seen, 1, seededRng(2)))).toEqual(['g3']);
  });

  it('completes a full round before repeating, across sessions', () => {
    const singles = grammar.filter((u) => !u.group);
    const history: AnswerEvent[] = [];
    const rounds: string[][] = [];
    const rng = seededRng(11);
    for (let s = 0; s < 6; s++) {
      const ids = questionIds(selectUnits(singles, seenCounts(history), 1, rng));
      history.push(...ids.map((id) => event(id)));
      rounds.push(ids);
    }
    const flat = rounds.flat();
    expect(new Set(flat.slice(0, 3)).size).toBe(3);
    expect(new Set(flat.slice(3, 6)).size).toBe(3);
  });
});
