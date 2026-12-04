import { describe, expect, it, vi } from 'vitest';
import type { AnswerEvent, FeedbackMode, Question } from '../repository';
import { identity, seededRng } from './random';
import { buildUnits } from './select';
import { correctOrders, displayOrder, isCorrect, Session, type SessionItem } from './session.svelte';
import { choice, group, ordering, set } from './test-fixtures';

function makeSession(feedback: FeedbackMode, questions: Question[] = [choice('q1'), choice('q2'), choice('q3')]) {
  let t = 1_000_000;
  const clock = {
    now: () => t,
    advance: (ms: number) => {
      t += ms;
    },
  };
  const units = buildUnits([set('a.yaml', questions)]);
  const session = new Session({ id: 'sess0001', mode: 'sprint', feedback, units, rng: seededRng(5), now: clock.now });
  return { session, clock };
}

function cur(s: Session): SessionItem {
  const it = s.current;
  if (!it) throw new Error('no current item');
  return it;
}

function at(s: Session, i: number): SessionItem {
  const it = s.items[i];
  if (!it) throw new Error(`no item ${i}`);
  return it;
}

/** Display position (1-based) of the original option index. */
function posOf(session: Session, option: number): number {
  return (session.current?.order.indexOf(option) ?? -1) + 1;
}

describe('displayOrder', () => {
  it('shuffles choice options by default', () => {
    const orders = new Set<string>();
    const rng = seededRng(1);
    for (let i = 0; i < 20; i++) orders.add(displayOrder(choice('q'), rng).join(','));
    expect(orders.size).toBeGreaterThan(1);
  });

  it('keeps listening options in file order (shuffle false)', () => {
    const q = choice('l', 'listening');
    expect(q.shuffle).toBe(false);
    const rng = seededRng(1);
    for (let i = 0; i < 20; i++) expect(displayOrder(q, rng)).toEqual([1, 2, 3, 4]);
  });

  it('never shows ordering tokens in a correct order when avoidable', () => {
    const q = ordering('o', { alternatives: [['x', 'w', 'y', 'z']] });
    const correct = correctOrders(q).map((o) => o.join(','));
    expect(correct).toEqual(['1,2,3,4', '2,1,3,4']);
    for (let seed = 0; seed < 100; seed++) {
      expect(correct).not.toContain(displayOrder(q, seededRng(seed)).join(','));
    }
  });
});

describe('isCorrect', () => {
  it('checks choice and ordering answers, including alternatives', () => {
    expect(isCorrect(choice('q'), { kind: 'choice', option: 2 })).toBe(true);
    expect(isCorrect(choice('q'), { kind: 'choice', option: 1 })).toBe(false);
    const o = ordering('o', { alternatives: [['x', 'w', 'y', 'z']] });
    expect(isCorrect(o, { kind: 'ordering', tokens: [1, 2, 3, 4] })).toBe(true);
    expect(isCorrect(o, { kind: 'ordering', tokens: [2, 1, 3, 4] })).toBe(true);
    expect(isCorrect(o, { kind: 'ordering', tokens: [4, 3, 2, 1] })).toBe(false);
    expect(isCorrect(o, { kind: 'unknown' })).toBe(false);
  });
});

describe('Session items', () => {
  it('expands groups into their questions in file order', () => {
    const units = buildUnits([set('a.yaml', [choice('s1')], [group('g', 'reading', [choice('r1'), choice('r2')])])]);
    const s = new Session({ id: 'sess0001', mode: 'sprint', feedback: 'end', units, rng: seededRng(1) });
    expect(s.items.map((i) => [i.question.id, i.group?.id ?? null])).toEqual([
      ['s1', null],
      ['r1', 'g'],
      ['r2', 'g'],
    ]);
  });
});

describe('Session with feedback at end', () => {
  it('produces exactly one event per question with the right result', () => {
    const { session } = makeSession('end');
    session.choose(posOf(session, 2)); // correct
    session.next();
    session.choose(posOf(session, 1)); // wrong
    session.next();
    session.unknown();
    const events = session.finish();
    expect(events.map((e) => [e.question, e.result])).toEqual([
      ['q1', 'correct'],
      ['q2', 'wrong'],
      ['q3', 'unknown'],
    ]);
    expect(session.counts()).toEqual({ correct: 1, wrong: 1, unknown: 1, unanswered: 0 });
  });

  it('records unanswered questions on finish and warns via openCount', () => {
    const { session } = makeSession('end');
    session.choose(1);
    expect(session.openCount).toBe(2);
    const events = session.finish();
    expect(events.map((e) => e.result)).toEqual([expect.stringMatching(/correct|wrong/), 'unanswered', 'unanswered']);
    expect(events[1]?.chosen).toBeNull();
  });

  it('allows changing answers until finish, then freezes them', () => {
    const { session } = makeSession('end');
    session.choose(posOf(session, 1));
    session.next();
    session.prev();
    expect(session.choose(posOf(session, 2))).toBe(true);
    expect(session.result(at(session, 0))).toBe('correct');
    session.finish();
    expect(session.choose(posOf(session, 1))).toBe(false);
    expect(session.result(at(session, 0))).toBe('correct');
  });

  it('stores chosen and order as original 1-based indices', () => {
    const { session } = makeSession('end');
    const order = [...cur(session).order];
    session.choose(1); // first displayed option
    const [e] = session.finish();
    expect(e?.order).toEqual(order);
    expect(e?.chosen).toEqual([order[0]]);
    expect(e).toMatchObject({ v: 1, session: 'sess0001', mode: 'sprint', feedback: 'end', set: 'a.yaml', group: null, section: 'grammar', format: 'choice' });
  });

  it('sums time on screen across visits until the last answer', () => {
    const { session, clock } = makeSession('end');
    clock.advance(3000);
    session.next(); // q1: 3000 ms, unanswered so far
    clock.advance(1000);
    session.prev();
    clock.advance(2000);
    session.choose(1); // q1: 5000 ms at answer
    clock.advance(9000); // reading after answering does not count
    const events = session.finish();
    expect(events[0]?.ms).toBe(5000);
    expect(events[1]?.ms).toBe(1000); // unanswered: whole time on screen
    expect(events[0]?.ts).toBe(new Date(1_000_000 + 6000).toISOString());
  });
});

describe('Session with immediate feedback', () => {
  it('counts an answer only after confirm, then locks it', () => {
    const { session } = makeSession('immediate');
    session.choose(posOf(session, 1));
    expect(session.result(cur(session))).toBe('unanswered');
    expect(session.revealed(cur(session))).toBe(false);
    expect(session.confirm()).toBe(true);
    expect(session.result(cur(session))).toBe('wrong');
    expect(session.revealed(cur(session))).toBe(true);
    expect(session.choose(posOf(session, 2))).toBe(false);
    expect(session.result(cur(session))).toBe('wrong');
  });

  it('confirm needs an answer', () => {
    const { session } = makeSession('immediate');
    expect(session.confirm()).toBe(false);
  });

  it('locks "I don\'t know" at once and reveals the answer', () => {
    const { session } = makeSession('immediate');
    session.unknown();
    expect(cur(session).locked).toBe(true);
    expect(session.revealed(cur(session))).toBe(true);
    expect(session.result(cur(session))).toBe('unknown');
  });

  it('logs a selected but unconfirmed answer as unanswered', () => {
    const { session } = makeSession('immediate');
    session.choose(1);
    expect(session.finish()[0]?.result).toBe('unanswered');
  });
});

describe('Session ordering', () => {
  const posOfToken = (s: Session, token: number) => cur(s).order.indexOf(token) + 1;

  it('builds the answer token by token with undo', () => {
    const { session } = makeSession('immediate', [ordering('o1')]);
    for (const t of [1, 2, 4]) session.pickToken(posOfToken(session, t));
    expect(session.pickToken(posOfToken(session, 1))).toBe(false); // already placed
    session.undoToken();
    expect(cur(session).draft).toEqual([1, 2]);
    session.pickToken(posOfToken(session, 3));
    expect(cur(session).answer).toBeNull();
    session.pickToken(posOfToken(session, 4));
    expect(cur(session).answer).toEqual({ kind: 'ordering', tokens: [1, 2, 3, 4] });
    session.undoToken();
    expect(cur(session).answer).toBeNull();
    session.pickToken(posOfToken(session, 4));
    session.confirm();
    const [e] = session.finish();
    expect(e).toMatchObject({ result: 'correct', format: 'ordering', chosen: [1, 2, 3, 4] });
    expect(e?.order).toHaveLength(4);
  });

  it('records a wrong order', () => {
    const { session } = makeSession('end', [ordering('o1')]);
    for (const t of [4, 3, 2, 1]) session.pickToken(posOfToken(session, t));
    expect(session.finish()[0]).toMatchObject({ result: 'wrong', chosen: [4, 3, 2, 1] });
  });

  it('supports "I don\'t know" for ordering', () => {
    const { session } = makeSession('end', [ordering('o1')]);
    session.pickToken(1);
    session.unknown();
    expect(cur(session).draft).toEqual([]);
    expect(session.finish()[0]).toMatchObject({ result: 'unknown', chosen: null });
  });
});

describe('Session.conclude', () => {
  it('evaluate writes all events in one batch', async () => {
    const { session } = makeSession('end');
    session.choose(1);
    const appendEvents = vi.fn<(e: AnswerEvent[]) => Promise<void>>(() => Promise.resolve());
    await session.conclude('evaluate', { appendEvents });
    expect(appendEvents).toHaveBeenCalledTimes(1);
    expect(appendEvents.mock.calls[0]?.[0].map((e) => e.result)).toEqual([
      expect.stringMatching(/correct|wrong/),
      'unanswered',
      'unanswered',
    ]);
    expect(session.finished).toBe(true);
  });

  it('discard writes nothing', async () => {
    const { session } = makeSession('end');
    session.choose(1);
    const appendEvents = vi.fn<(e: AnswerEvent[]) => Promise<void>>(() => Promise.resolve());
    await session.conclude('discard', { appendEvents });
    expect(appendEvents).not.toHaveBeenCalled();
    expect(session.finished).toBe(true);
  });
});

describe('identity', () => {
  it('is 1..n', () => {
    expect(identity(3)).toEqual([1, 2, 3]);
  });
});

describe('Session suspend', () => {
  it('does not count time while suspended', () => {
    const { session, clock } = makeSession('end');
    clock.advance(1000);
    session.suspend();
    clock.advance(60_000);
    session.resume();
    clock.advance(500);
    session.choose(1);
    expect(session.finish()[0]?.ms).toBe(1500);
  });
});

describe('audio plays', () => {
  function audioSession(audioPlays: number | null = null) {
    const units = buildUnits([set('a.yaml', [choice('l1', 'listening')], [group('lg', 'listening', [choice('l2', 'listening')])])]);
    return new Session({ id: 'sess0001', mode: 'mini_exam', feedback: 'end', units, rng: seededRng(1), audioPlays });
  }

  it('is unlimited without a limit', () => {
    const s = audioSession();
    for (let i = 0; i < 5; i++) expect(s.startPlay('lg')).toBe(true);
    expect(s.playsLeft('lg')).toBeNull();
  });

  it('counts plays per audio owner and stops at the limit', () => {
    const s = audioSession(2);
    expect(s.playsLeft('lg')).toBe(2);
    expect(s.startPlay('lg')).toBe(true);
    expect(s.playsLeft('lg')).toBe(1);
    expect(s.startPlay('lg')).toBe(true);
    expect(s.playsLeft('lg')).toBe(0);
    expect(s.startPlay('lg')).toBe(false);
    expect(s.playsLeft('lg')).toBe(0);
    // Another audio has its own count.
    expect(s.playsLeft('l1')).toBe(2);
  });

  it('keeps the count when going back and forth', () => {
    const s = audioSession(1);
    expect(s.startPlay('l1')).toBe(true);
    s.next();
    s.prev();
    expect(s.playsLeft('l1')).toBe(0);
    expect(s.startPlay('l1')).toBe(false);
  });

  it('lifts the limit for the review after finishing', () => {
    const s = audioSession(1);
    s.startPlay('lg');
    s.finish();
    expect(s.playsLeft('lg')).toBeNull();
    expect(s.startPlay('lg')).toBe(true);
  });
});

describe('countsBySection', () => {
  it('counts results per section in order of appearance', () => {
    const units = buildUnits([set('a.yaml', [choice('v1', 'vocabulary'), choice('v2', 'vocabulary'), choice('g1'), choice('l1', 'listening')])]);
    const s = new Session({ id: 'sess0001', mode: 'mini_exam', feedback: 'end', units, rng: seededRng(1) });
    s.choose(posOf(s, 2)); // v1 correct
    s.next();
    s.unknown(); // v2
    s.next();
    s.choose(posOf(s, 1)); // g1 wrong
    s.finish();
    expect(s.countsBySection()).toEqual([
      { section: 'vocabulary', counts: { correct: 1, wrong: 0, unknown: 1, unanswered: 0 } },
      { section: 'grammar', counts: { correct: 0, wrong: 1, unknown: 0, unanswered: 0 } },
      { section: 'listening', counts: { correct: 0, wrong: 0, unknown: 0, unanswered: 1 } },
    ]);
  });
});

describe('window', () => {
  it('limits navigation and answers to [from, to)', () => {
    const { session: s } = makeSession('end', [choice('q1'), choice('q2'), choice('q3'), choice('q4')]);
    s.setWindow({ from: 1, to: 3 });
    expect(s.index).toBe(1);
    expect(s.prev()).toBe(false);
    expect(s.goTo(3)).toBe(false);
    expect(s.next()).toBe(true);
    expect(s.choose(1)).toBe(true);
    expect(s.editable(at(s, 0))).toBe(false);
    expect(s.editable(at(s, 3))).toBe(false);
  });

  it('locks everything with an empty window and frees navigation after finishing', () => {
    const { session: s } = makeSession('end');
    s.setWindow({ from: 3, to: 3 });
    expect(s.choose(1)).toBe(false);
    expect(s.goTo(1)).toBe(false);
    s.finish();
    expect(s.goTo(1)).toBe(true);
  });
});

describe('snapshot', () => {
  it('restores answers, position, plays, window, and time', () => {
    let t = 1_000_000;
    const clock = { now: () => t, advance: (ms: number) => void (t += ms) };
    const units = buildUnits([set('a.yaml', [choice('q1'), choice('q2'), choice('q3')])]);
    const s = new Session({ id: 'sess0001', mode: 'full_exam', feedback: 'end', units, rng: seededRng(5), audioPlays: 2, now: clock.now });
    s.setWindow({ from: 0, to: 2 });
    s.choose(posOf(s, 2));
    clock.advance(4000);
    s.next();
    s.startPlay('x');
    clock.advance(1000);
    const snap = JSON.parse(JSON.stringify(s.snapshot())) as ReturnType<Session['snapshot']>;

    const r = Session.restore(snap, clock.now);
    expect(r.index).toBe(1);
    expect(r.window).toEqual({ from: 0, to: 2 });
    expect(r.playsLeft('x')).toBe(1);
    expect(at(r, 1).ms).toBe(1000);
    expect(r.goTo(2)).toBe(false);
    expect(r.finish().map((e) => e.result)).toEqual(['correct', 'unanswered', 'unanswered']);
    expect(r.id).toBe('sess0001');
  });
});
