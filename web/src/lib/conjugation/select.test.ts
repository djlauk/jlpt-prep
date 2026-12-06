import { describe, expect, it } from 'vitest';
import type { ConjugationEvent, Verb, VerbList } from '../repository/types';
import { seededRng } from '../session/random';
import { drillPool, drillSeen, pairKey, selectDrill } from './select';

const verb = (id: string, level: string, skip: Verb['skip'] = []): Verb => ({
  id,
  verb: '書[か]く',
  class: 'godan',
  level,
  meaning: { en: 'x' },
  tags: [],
  skip,
});

const lists: VerbList[] = [
  { id: 'a.yaml', schema: 1, title: 'A', level: 'N5', defaultLanguage: 'en', verbs: [verb('v1', 'N5'), verb('v2', 'N4', ['te'])] },
  { id: 'b.yaml', schema: 1, title: 'B', level: 'N3', defaultLanguage: 'en', verbs: [verb('v3', 'N3')] },
];

const event = (question: string, form: ConjugationEvent['form'], result: ConjugationEvent['result']): ConjugationEvent => ({
  v: 1,
  ts: '2026-12-06T09:00:00Z',
  session: 's1',
  mode: 'conjugation',
  feedback: 'immediate',
  question,
  group: null,
  set: 'a.yaml',
  section: 'conjugation',
  format: 'typed',
  result,
  ms: 100,
  chosen: null,
  order: null,
  form,
});

describe('drillPool', () => {
  it('pairs verbs of the chosen levels with the chosen forms, minus skipped ones', () => {
    const pool = drillPool(lists, { levels: ['N5', 'N4'], forms: ['te', 'nai'] });
    expect(pool.map((p) => `${p.list} ${p.verb.id} ${p.form}`)).toEqual(['a.yaml v1 te', 'a.yaml v1 nai', 'a.yaml v2 nai']);
  });
});

describe('drillSeen', () => {
  it('counts answered pairs only', () => {
    const seen = drillSeen([event('v1', 'te', 'correct'), event('v1', 'te', 'unknown'), event('v1', 'nai', 'unanswered')]);
    expect(seen.get(pairKey('v1', 'te'))).toBe(2);
    expect(seen.has(pairKey('v1', 'nai'))).toBe(false);
  });
});

describe('selectDrill', () => {
  const pool = drillPool(lists, { levels: ['N5', 'N4', 'N3'], forms: ['te', 'nai'] });

  it('takes the least seen pairs first', () => {
    const seen = new Map([
      [pairKey('v1', 'te'), 3],
      [pairKey('v1', 'nai'), 1],
      [pairKey('v3', 'te'), 1],
    ]);
    const got = selectDrill(pool, seen, 2, seededRng(1)).map((p) => pairKey(p.verb.id, p.form));
    expect(got.sort()).toEqual([pairKey('v2', 'nai'), pairKey('v3', 'nai')].sort());
  });

  it('returns at most the pool', () => {
    expect(selectDrill(pool, new Map(), 99, seededRng(2))).toHaveLength(pool.length);
    expect(selectDrill(pool, new Map(), 0, seededRng(2))).toHaveLength(0);
  });

  it('varies with the random source', () => {
    const a = selectDrill(pool, new Map(), 5, seededRng(1)).map((p) => pairKey(p.verb.id, p.form));
    const b = selectDrill(pool, new Map(), 5, seededRng(7)).map((p) => pairKey(p.verb.id, p.form));
    expect(a).not.toEqual(b);
  });
});
