import { describe, expect, it } from 'vitest';
import type { Verb } from '../repository/types';
import { Drill } from './drill.svelte';
import type { DrillItem } from './select';
import { adjectiveWord, verbWord } from './word';

const taberu: Verb = { id: 'v-taberu', verb: '食[た]べる', class: 'ichidan', level: 'N5', meaning: { en: 'to eat' }, tags: [], skip: [] };
const kaku: Verb = { id: 'v-kaku', verb: '書[か]く', class: 'godan', level: 'N5', meaning: { en: 'to write' }, tags: [], skip: [] };

const items: DrillItem[] = [
  { word: verbWord(taberu), list: 'a.yaml', language: 'en', form: 'potential' },
  { word: verbWord(kaku), list: 'a.yaml', language: 'en', form: 'te' },
  { word: verbWord(kaku), list: 'a.yaml', language: 'en', form: 'nai' },
];

function clock(start = 1_000_000) {
  let t = start;
  return { now: () => t, tick: (ms: number) => (t += ms) };
}

describe('Drill', () => {
  it('checks answers with immediate feedback and waits for next', () => {
    const c = clock();
    const d = new Drill({ id: 'sess0001', feedback: 'immediate', items, now: c.now });
    c.tick(3000);
    expect(d.submit('tabereru')).toMatchObject({ result: 'wrong', typed: 'たべれる', hint: 'ranuki', ms: 3000 });
    expect(d.index).toBe(0); // the feedback stays until next
    expect(d.submit('たべられる')).toBeNull(); // answered once only
    expect(d.next()).toBe(true);
    c.tick(1000);
    expect(d.submit('書いて')).toMatchObject({ result: 'correct', typed: '書いて', ms: 1000 });
    d.next();
    expect(d.submit('  ')).toMatchObject({ result: 'unknown', typed: null });
    expect(d.next()).toBe(false);
    expect(d.current).toBeNull();
    expect(d.complete).toBe(true);
    expect(d.counts()).toEqual({ correct: 1, wrong: 1, unknown: 1, unanswered: 0 });
  });

  it('moves on at once with feedback at the end', () => {
    const d = new Drill({ id: 'sess0001', feedback: 'end', items });
    d.submit('たべられる');
    expect(d.index).toBe(1);
    expect(d.answers[0]?.result).toBe('correct');
  });

  it('writes one event per item, open items unanswered', () => {
    const c = clock(Date.UTC(2026, 11, 6, 9));
    const d = new Drill({ id: 'sess0001', feedback: 'immediate', items, now: c.now });
    c.tick(2000);
    d.submit('たべれる');
    d.next();
    c.tick(5000);
    d.finish();
    expect(d.submit('かいて')).toBeNull();
    const ev = d.events();
    expect(ev).toHaveLength(3);
    expect(ev[0]).toEqual({
      v: 1,
      ts: '2026-12-06T09:00:02.000Z',
      session: 'sess0001',
      mode: 'conjugation',
      feedback: 'immediate',
      question: 'v-taberu',
      group: null,
      set: 'a.yaml',
      section: 'conjugation',
      format: 'typed',
      result: 'wrong',
      ms: 2000,
      chosen: null,
      order: null,
      form: 'potential',
      typed: 'たべれる',
    });
    expect(ev[1]).toMatchObject({ result: 'unanswered', ms: 5000, form: 'te' });
    expect(ev[1]).not.toHaveProperty('typed');
    expect(ev[2]).toMatchObject({ result: 'unanswered', ms: 0 });
    expect(d.counts()).toEqual({ correct: 0, wrong: 1, unknown: 0, unanswered: 2 });
  });

  it('drills adjectives like verbs', () => {
    const takai = adjectiveWord({ id: 'a-takai', adjective: '高[たか]い', class: 'i', level: 'N5', meaning: { en: 'high' }, tags: [], skip: [] });
    const d = new Drill({ id: 'sess0001', feedback: 'immediate', items: [{ word: takai, list: 'adj.yaml', language: 'en', form: 'adj_polite_past' }] });
    expect(d.submit('takaideshita')).toMatchObject({ result: 'wrong', typed: 'たかいでした', hint: 'ideshita' });
    d.finish();
    expect(d.events()[0]).toMatchObject({ question: 'a-takai', set: 'adj.yaml', form: 'adj_polite_past', result: 'wrong' });
  });

  it('records a hint only for the item it was shown on, and only before answering', () => {
    const d = new Drill({ id: 'sess0001', feedback: 'immediate', items });
    d.submit('たべられる');
    d.showHint(); // after the answer: no effect
    expect(d.currentHinted).toBe(false);
    d.next();
    d.showHint();
    expect(d.currentHinted).toBe(true);
    d.submit('かいて');
    d.next();
    d.finish();
    const ev = d.events();
    expect(ev[0]).not.toHaveProperty('hint');
    expect(ev[1]).toMatchObject({ result: 'correct', hint: true });
    expect(ev[2]).not.toHaveProperty('hint');
  });
});
