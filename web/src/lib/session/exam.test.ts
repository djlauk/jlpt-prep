import { describe, expect, it } from 'vitest';
import type { Exam } from '../repository';
import { ExamRun, examUnits, formatClock, partSizes } from './exam.svelte';
import { assembleExam } from './fullexam';
import { seededRng } from './random';
import { buildUnits } from './select';
import { Session } from './session.svelte';
import { choice, group, set } from './test-fixtures';

const MIN = 60_000;

const exam: Exam = {
  id: 'n4.yaml',
  schema: 1,
  title: { en: 'Test' },
  level: 'N4',
  audioPlays: 1,
  parts: [
    { id: 'one', title: { en: 'One' }, minutes: 10, questions: [{ section: 'vocabulary', count: 2 }, { section: 'grammar', count: 1 }] },
    { id: 'two', title: { en: 'Two' }, minutes: 5, questions: [{ section: 'listening', count: 2 }] },
  ],
  scoring: {
    passTotal: 10,
    sections: [
      { id: 'language', title: { en: 'Language' }, sections: ['vocabulary', 'grammar'], max: 60, pass: 5 },
      { id: 'listening', title: { en: 'Listening' }, sections: ['listening'], max: 40, pass: 5 },
    ],
  },
};

const library = [
  set(
    'a.yaml',
    [choice('v1', 'vocabulary'), choice('v2', 'vocabulary'), choice('g1')],
    [group('lg', 'listening', [choice('l1', 'listening'), choice('l2', 'listening')])],
  ),
];

function start() {
  let t = 1_000_000;
  const clock = { now: () => t, advance: (ms: number) => void (t += ms) };
  const draws = assembleExam(buildUnits(library), exam, new Map(), seededRng(3));
  const session = new Session({
    id: 'exam0001',
    mode: 'full_exam',
    feedback: 'end',
    units: examUnits(draws),
    rng: seededRng(4),
    audioPlays: exam.audioPlays,
    now: clock.now,
  });
  const run = ExamRun.start({ exam, session, partSizes: partSizes(draws), now: clock.now });
  return { run, session, clock };
}

describe('formatClock', () => {
  it('shows m:ss, or h:mm:ss from one hour, rounding up', () => {
    expect(formatClock(0)).toBe('0:00');
    expect(formatClock(1)).toBe('0:01');
    expect(formatClock(59_001)).toBe('1:00');
    expect(formatClock(25 * MIN)).toBe('25:00');
    expect(formatClock(65 * MIN + 5000)).toBe('1:05:05');
    expect(formatClock(-5)).toBe('0:00');
  });
});

describe('ExamRun', () => {
  it('runs the first part with its deadline and only its items', () => {
    const { run, session } = start();
    expect(run.bounds).toEqual([0, 3, 5]);
    expect(session.items.slice(0, 3).map((it) => it.question.section).sort()).toEqual(['grammar', 'vocabulary', 'vocabulary']);
    expect(run.phase).toBe('part');
    expect(run.remaining()).toBe(10 * MIN);
    expect(session.goTo(3)).toBe(false);
    expect(session.goTo(2)).toBe(true);
  });

  it('ends a part when time is up, pauses without a limit, then starts the next', () => {
    const { run, session, clock } = start();
    clock.advance(10 * MIN - 1);
    expect(run.tick()).toBe(false);
    clock.advance(1);
    expect(run.tick()).toBe(true);
    expect(run).toMatchObject({ phase: 'pause', lastEnd: 'time', part: 0 });
    expect(session.choose(1)).toBe(false);
    clock.advance(60 * MIN);
    expect(run.tick()).toBe(false);
    expect(run.phase).toBe('pause');

    expect(run.continue()).toBe(true);
    expect(run).toMatchObject({ phase: 'part', part: 1 });
    expect(session.index).toBe(3);
    expect(run.remaining()).toBe(5 * MIN);
    // Earlier parts stay locked.
    expect(session.goTo(0)).toBe(false);
  });

  it('ends early on request and is done after the last part', () => {
    const { run } = start();
    run.endPart('user');
    expect(run).toMatchObject({ phase: 'pause', lastEnd: 'user' });
    run.continue();
    expect(run.isLastPart).toBe(true);
    run.endPart('user');
    expect(run.phase).toBe('done');
    expect(run.draft()).toBeNull();
    expect(run.continue()).toBe(false);
  });

  it('continues from a draft with the wall clock running on', () => {
    const { run, session, clock } = start();
    session.choose(1);
    clock.advance(3 * MIN);
    const draft = JSON.parse(JSON.stringify(run.draft())) as unknown;

    clock.advance(2 * MIN); // closed meanwhile
    const back = ExamRun.restore(draft, clock.now);
    expect(back).not.toBeNull();
    expect(back?.remaining()).toBe(5 * MIN);
    expect(back?.session.items[0]?.answer).not.toBeNull();
    expect(back?.session.id).toBe('exam0001');

    clock.advance(6 * MIN);
    const late = ExamRun.restore(draft, clock.now);
    expect(late).toMatchObject({ phase: 'pause', lastEnd: 'time' });
  });

  it('is done when the last part ran out while closed', () => {
    const { run, clock } = start();
    run.endPart('user');
    run.continue();
    const draft = JSON.parse(JSON.stringify(run.draft())) as unknown;
    clock.advance(5 * MIN);
    expect(ExamRun.restore(draft, clock.now)?.phase).toBe('done');
  });

  it('rejects unusable drafts', () => {
    const { run } = start();
    const good = JSON.parse(JSON.stringify(run.draft())) as Record<string, unknown>;
    expect(ExamRun.restore(null)).toBeNull();
    expect(ExamRun.restore({ ...good, v: 2 })).toBeNull();
    expect(ExamRun.restore({ ...good, bounds: [0, 3] })).toBeNull();
    expect(ExamRun.restore({ ...good, part: 2 })).toBeNull();
    expect(ExamRun.restore({ ...good, phase: 'done' })).toBeNull();
  });
});
