import { describe, expect, it } from 'vitest';
import type { AnswerEvent, Result, Section } from '../repository';
import { choice, group, set } from '../session/test-fixtures';
import {
  ALL_EVENTS,
  chronological,
  filterEvents,
  filterOptions,
  indexQuestions,
  MIN_ANSWERS,
  orphanedAnswers,
  questionProgress,
  questionState,
  rate,
  sectionStats,
  sessions,
  stateCounts,
  tally,
  weakQuestions,
  weakTags,
  weeklyTrend,
  weekStart,
  type CountedResult,
} from './stats';

let seq = 0;

/** One event; ts counts up by a minute from a fixed start unless given. */
function ev(question: string, result: Result, extra: Partial<AnswerEvent> = {}): AnswerEvent {
  seq++;
  return {
    v: 1,
    ts: new Date(Date.UTC(2026, 10, 2, 8, 0) + seq * 60_000).toISOString(),
    session: 's1',
    mode: 'sprint',
    feedback: 'immediate',
    question,
    group: null,
    set: 'a.yaml',
    section: 'grammar',
    format: 'choice',
    result,
    ms: 1000,
    chosen: result === 'correct' ? [2] : result === 'wrong' ? [1] : null,
    order: [1, 2, 3, 4],
    ...extra,
  };
}

function many(n: number, result: Result, extra: Partial<AnswerEvent> = {}): AnswerEvent[] {
  return Array.from({ length: n }, (_, i) => ev(`q${i}`, result, extra));
}

describe('tally and rate', () => {
  it('counts results separately and leaves out unanswered', () => {
    const t = tally([ev('a', 'correct'), ev('b', 'wrong'), ev('c', 'unknown'), ev('d', 'unanswered'), ev('e', 'correct')]);
    expect(t).toEqual({ correct: 2, wrong: 1, unknown: 1, total: 4 });
  });

  it('gives a rate only from MIN_ANSWERS answers', () => {
    expect(MIN_ANSWERS).toBe(10);
    expect(rate(tally(many(9, 'correct')))).toBeNull();
    expect(rate(tally([...many(9, 'correct'), ev('x', 'unknown')]))).toBe(0.9);
    // unanswered does not help reach the minimum
    expect(rate(tally([...many(9, 'correct'), ev('x', 'unanswered')]))).toBeNull();
  });
});

describe('sectionStats', () => {
  it('uses only the last windowSize answers of the section', () => {
    const events = [...many(20, 'wrong'), ...many(5, 'correct', { section: 'reading' }), ...many(10, 'correct')];
    const s = sectionStats(events, 'grammar', 10);
    expect(s.window).toEqual({ correct: 10, wrong: 0, unknown: 0, total: 10 });
    expect(s.overall).toEqual({ correct: 10, wrong: 20, unknown: 0, total: 30 });
  });

  it('lets old failures drop out as new answers come in', () => {
    const early = many(50, 'wrong');
    const later: AnswerEvent[] = [];
    const rates: (number | null)[] = [];
    for (let i = 0; i < 50; i++) {
      later.push(ev(`n${i}`, 'correct'));
      rates.push(rate(sectionStats([...early, ...later], 'grammar', 50).window));
    }
    expect(rates[0]).toBe(1 / 50);
    expect(rates.at(-1)).toBe(1);
    // steadily up, never down
    expect(rates.every((r, i) => i === 0 || (r ?? 0) >= (rates[i - 1] ?? 0))).toBe(true);
    // the overall value still remembers them
    expect(rate(sectionStats([...early, ...later], 'grammar', 50).overall)).toBe(0.5);
  });

  it('skips unanswered when filling the window', () => {
    const events = [...many(10, 'correct'), ...many(5, 'unanswered')];
    expect(sectionStats(events, 'grammar', 10).window.total).toBe(10);
  });
});

describe('questionState (D1)', () => {
  const cases: [CountedResult[], string][] = [
    [[], 'new'],
    [['unknown'], 'new'],
    [['correct'], 'shaky'],
    [['correct', 'correct'], 'shaky'],
    [['correct', 'correct', 'correct'], 'solid'],
    [['wrong'], 'shaky'],
    [['wrong', 'wrong', 'correct', 'correct', 'correct'], 'solid'],
    [['correct', 'correct', 'correct', 'wrong'], 'shaky'],
    [['correct', 'correct', 'correct', 'unknown'], 'new'],
    [['unknown', 'correct'], 'shaky'],
    [['correct', 'correct', 'wrong', 'correct', 'correct'], 'shaky'],
  ];
  it.each(cases)('%j → %s', (results, want) => {
    expect(questionState(results)).toBe(want);
  });
});

describe('questionProgress', () => {
  it('follows each question in time order and ignores unanswered', () => {
    const p = questionProgress(
      chronological([
        ev('a', 'wrong'),
        ev('b', 'correct'),
        ev('a', 'correct'),
        ev('a', 'unanswered'),
        ev('a', 'correct'),
        ev('a', 'correct'),
      ]),
    );
    expect(p.get('a')).toMatchObject({ state: 'solid', answers: 4, recent: ['wrong', 'correct', 'correct', 'correct'] });
    expect(p.get('b')?.state).toBe('shaky');
  });

  it('orders by time, not by file position', () => {
    const late = ev('a', 'wrong', { ts: '2026-11-10T10:00:00Z' });
    const early = [ev('a', 'correct', { ts: '2026-11-09T10:00:00Z' }), ev('a', 'correct', { ts: '2026-11-09T10:01:00Z' }), ev('a', 'correct', { ts: '2026-11-09T10:02:00Z' })];
    expect(questionProgress(chronological([late, ...early])).get('a')?.state).toBe('shaky');
  });

  it('finds the wrong option chosen most often', () => {
    const p = questionProgress([
      ev('a', 'wrong', { chosen: [3] }),
      ev('a', 'wrong', { chosen: [4] }),
      ev('a', 'wrong', { chosen: [3] }),
      ev('a', 'correct', { chosen: [2] }),
      ev('b', 'wrong', { format: 'ordering', chosen: [2, 1, 3] }),
    ]);
    expect(p.get('a')?.confusedWith).toEqual({ option: 3, count: 2 });
    expect(p.get('b')?.confusedWith).toBeNull();
  });
});

describe('library links', () => {
  const sets = [
    set('a.yaml', [choice('q1', 'grammar', { tags: ['te-form'] }), choice('q2', 'grammar'), choice('q3', 'vocabulary')], [
      { ...group('g1', 'reading', [choice('g1q1', 'reading'), choice('g1q2', 'reading')]), tags: ['diary'] },
    ]),
  ];
  const known = indexQuestions(sets);

  it('counts states per section; unanswered questions are new', () => {
    const progress = questionProgress([ev('q1', 'correct'), ev('q1', 'correct'), ev('q1', 'correct'), ev('q2', 'wrong')]);
    expect(stateCounts(known, progress, 'grammar')).toEqual({ new: 0, shaky: 1, solid: 1 });
    expect(stateCounts(known, progress, 'vocabulary')).toEqual({ new: 1, shaky: 0, solid: 0 });
    expect(stateCounts(known, progress, 'reading')).toEqual({ new: 2, shaky: 0, solid: 0 });
  });

  it('counts answers to questions that no longer exist', () => {
    const events = [ev('q1', 'correct'), ev('gone', 'wrong'), ev('gone', 'unanswered'), ev('gone2', 'correct')];
    expect(orphanedAnswers(events, known)).toBe(2);
    // They still count for the section (D4).
    expect(sectionStats(events, 'grammar', 50).overall.total).toBe(3);
  });

  it('lists weak questions: not solid, existing, latest first', () => {
    const events = [ev('q2', 'wrong'), ev('gone', 'wrong'), ev('q1', 'correct'), ev('q1', 'correct'), ev('q1', 'correct'), ev('q3', 'unknown')];
    const weak = weakQuestions(questionProgress(events), known);
    expect(weak.map((w) => w.question.id)).toEqual(['q3', 'q2']);
    expect(weak[0]?.set.id).toBe('a.yaml');
  });

  it('ranks tags by share correct, with group tags and the minimum', () => {
    const events = [
      ...Array.from({ length: 10 }, () => ev('q1', 'wrong')),
      ...Array.from({ length: 5 }, () => ev('g1q1', 'correct', { section: 'reading' })),
      ...Array.from({ length: 5 }, () => ev('g1q2', 'wrong', { section: 'reading' })),
      ...Array.from({ length: 9 }, () => ev('q2', 'wrong')), // no tag
    ];
    const tags = weakTags(events, known, 50);
    expect(tags.map((t) => t.tag)).toEqual(['te-form', 'diary']);
    expect(tags[1]?.window).toEqual({ correct: 5, wrong: 5, unknown: 0, total: 10 });
    // Below the minimum: no rate, not listed.
    expect(weakTags(events.slice(0, 9), known, 50)).toEqual([]);
  });
});

describe('weekly trend', () => {
  it('starts weeks on Monday, local time', () => {
    const sunday = new Date(2026, 10, 15, 23, 30);
    const monday = new Date(2026, 10, 16, 0, 10);
    expect(weekStart(sunday)).toEqual(new Date(2026, 10, 9));
    expect(weekStart(monday)).toEqual(new Date(2026, 10, 16));
  });

  it('puts answers into the right week, oldest week first', () => {
    const now = new Date(2026, 10, 18, 12, 0); // Wednesday
    const at = (d: Date, result: Result, section: Section = 'grammar') => ev('q', result, { ts: d.toISOString(), section });
    const events = [
      at(new Date(2026, 10, 16, 0, 0), 'correct'), // this Monday 00:00
      at(new Date(2026, 10, 15, 23, 59), 'wrong'), // last Sunday
      at(new Date(2026, 10, 15, 23, 59), 'correct', 'reading'),
      at(new Date(2026, 8, 1), 'wrong'), // too old
    ];
    const weeks = weeklyTrend(events, 'grammar', now, 8);
    expect(weeks).toHaveLength(8);
    expect(weeks.at(-1)?.start).toEqual(new Date(2026, 10, 16));
    expect(weeks[0]?.start).toEqual(new Date(2026, 8, 28));
    expect(weeks.at(-1)?.tally.total).toBe(1);
    expect(weeks.at(-2)?.tally).toEqual({ correct: 0, wrong: 1, unknown: 0, total: 1 });
    expect(weeks.reduce((n, w) => n + w.tally.total, 0)).toBe(2);
  });
});

describe('filters and sessions', () => {
  it('filters by mode and feedback and offers what occurs', () => {
    const events = [ev('a', 'correct'), ev('b', 'wrong', { feedback: 'end' })];
    expect(filterEvents(events, ALL_EVENTS)).toHaveLength(2);
    expect(filterEvents(events, { mode: 'sprint', feedback: 'end' }).map((e) => e.question)).toEqual(['b']);
    expect(filterOptions(events)).toEqual({ modes: ['sprint'], feedback: ['end', 'immediate'] });
  });

  it('summarizes sessions, latest first', () => {
    const events = [
      ev('a', 'correct', { session: 's1' }),
      ev('b', 'unanswered', { session: 's1', section: 'reading' }),
      ev('c', 'unknown', { session: 's2', feedback: 'end' }),
    ];
    const s = sessions(events);
    expect(s.map((x) => x.session)).toEqual(['s2', 's1']);
    expect(s[1]).toMatchObject({ sections: ['grammar', 'reading'], unanswered: 1, tally: { correct: 1, total: 1 } });
    expect(s[0]?.feedback).toBe('end');
  });
});
