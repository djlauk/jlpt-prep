import { describe, expect, it } from 'vitest';
import type { AnswerEvent, Result } from '../repository';
import { seededRng } from './random';
import { buildUnits, filterUnits, levelsOf, poolSize, seenCounts, selectExam, selectUnits, type Unit } from './select';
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

describe('selectUnits counting units', () => {
  const grammar = filterUnits(buildUnits(library), { section: 'grammar', level: 'N4' }); // g1 g2 g3 grp(3)

  it('stops after count units, whatever their size', () => {
    for (let seed = 0; seed < 20; seed++) {
      expect(selectUnits(grammar, new Map(), 2, seededRng(seed), 'units')).toHaveLength(2);
    }
  });

  it('measures pools in questions or units', () => {
    expect(poolSize(grammar, 'questions')).toBe(6);
    expect(poolSize(grammar, 'units')).toBe(4);
  });
});

describe('selectExam', () => {
  const exam = [
    set(
      'e.yaml',
      [
        choice('v1', 'vocabulary'),
        choice('v2', 'vocabulary'),
        choice('v3', 'vocabulary'),
        choice('g1'),
        choice('g2'),
        choice('l1', 'listening'),
        { ...choice('v5', 'vocabulary'), level: 'N5' },
      ],
      [
        group('r1', 'reading', [choice('r1a', 'reading'), choice('r1b', 'reading'), choice('r1c', 'reading')]),
        group('r2', 'reading', [choice('r2a', 'reading'), choice('r2b', 'reading')]),
        group('l2', 'listening', [choice('l2a', 'listening'), choice('l2b', 'listening')]),
      ],
    ),
  ];
  const units = buildUnits(exam);
  const setup = { order: ['reading', 'vocabulary', 'grammar', 'listening'] as const, vocabulary: 2, grammar: 5, reading: 1, listening: 2 };

  it('follows the section order and leaves out sections with count 0', () => {
    const parts = selectExam(units, { ...setup, order: [...setup.order], grammar: 0 }, 'N4', new Map(), seededRng(1));
    expect(parts.map((p) => p.section)).toEqual(['reading', 'vocabulary', 'listening']);
  });

  it('counts reading and listening in units, the rest in questions', () => {
    for (let seed = 0; seed < 20; seed++) {
      const parts = selectExam(units, { ...setup, order: [...setup.order] }, 'N4', new Map(), seededRng(seed));
      const by = Object.fromEntries(parts.map((p) => [p.section, p]));
      expect(by['reading']?.units).toHaveLength(1);
      expect(by['reading']?.by).toBe('units');
      expect(questionIds(by['vocabulary']?.units ?? [])).toHaveLength(2);
      expect(by['listening']?.units).toHaveLength(2);
    }
  });

  it('reports what is available and gives what there is', () => {
    const parts = selectExam(units, { ...setup, order: [...setup.order] }, 'N4', new Map(), seededRng(2));
    const grammar = parts.find((p) => p.section === 'grammar');
    expect(grammar).toMatchObject({ wanted: 5, available: 2, by: 'questions' });
    expect(questionIds(grammar?.units ?? []).sort()).toEqual(['g1', 'g2']);
    expect(parts.find((p) => p.section === 'reading')).toMatchObject({ wanted: 1, available: 2 });
  });

  it('applies the level filter', () => {
    const parts = selectExam(units, { ...setup, order: [...setup.order], vocabulary: 10 }, 'N5', new Map(), seededRng(3));
    expect(parts.find((p) => p.section === 'vocabulary')).toMatchObject({ available: 1 });
    expect(parts.find((p) => p.section === 'reading')).toMatchObject({ available: 0, units: [] });
  });

  it('prefers unseen units, like a sprint', () => {
    const seen = seenCounts([event('r1a'), event('r1b'), event('r1c')]);
    for (let seed = 0; seed < 20; seed++) {
      const parts = selectExam(units, { ...setup, order: [...setup.order] }, null, seen, seededRng(seed));
      expect(parts.find((p) => p.section === 'reading')?.units.map((u) => u.id)).toEqual(['r2']);
    }
  });

  it('shuffles within a section', () => {
    const orders = new Set<string>();
    for (let seed = 0; seed < 30; seed++) {
      const parts = selectExam(units, { ...setup, order: [...setup.order], vocabulary: 3 }, 'N4', new Map(), seededRng(seed));
      orders.add(questionIds(parts.find((p) => p.section === 'vocabulary')?.units ?? []).join(','));
    }
    expect(orders.size).toBeGreaterThan(1);
  });
});
