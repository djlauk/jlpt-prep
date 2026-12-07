import { describe, expect, it } from 'vitest';
import type { AdjectiveList, ConjugationEvent, Verb, VerbList } from '../repository/types';
import { conjugationStats, weakForms, weakWords } from './conjugation';

let minute = 0;
function ev(question: string, form: ConjugationEvent['form'], result: ConjugationEvent['result']): ConjugationEvent {
  minute++;
  return {
    v: 1,
    ts: new Date(Date.UTC(2026, 11, 6, 9, minute)).toISOString(),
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
  };
}

const verb = (id: string): Verb => ({ id, verb: '書[か]く', class: 'godan', level: 'N5', meaning: { en: 'x' }, tags: [], skip: [] });
const lists: VerbList[] = [{ id: 'a.yaml', schema: 1, title: 'A', level: 'N5', defaultLanguage: 'en', verbs: [verb('v1'), verb('v2'), verb('v3')] }];
const adjLists: AdjectiveList[] = [
  {
    id: 'adj.yaml',
    schema: 1,
    title: 'Adj',
    level: 'N5',
    defaultLanguage: 'en',
    adjectives: [{ id: 'a1', adjective: '高[たか]い', class: 'i', level: 'N5', meaning: { en: 'high' }, tags: [], skip: [] }],
  },
];

describe('conjugationStats', () => {
  it('tallies per form in drill order, window and overall, without unanswered', () => {
    const events = [
      ev('v1', 'te', 'wrong'),
      ev('v1', 'te', 'correct'),
      ev('v1', 'te', 'correct'),
      ev('v1', 'masu', 'unknown'),
      ev('v1', 'masu', 'unanswered'),
    ];
    const s = conjugationStats(events, 2);
    expect(s.overall).toEqual({ correct: 2, wrong: 1, unknown: 1, total: 4 });
    expect(s.window).toEqual({ correct: 1, wrong: 0, unknown: 1, total: 2 });
    expect(s.forms.map((f) => f.form)).toEqual(['masu', 'te']);
    expect(s.forms[1]?.window).toEqual({ correct: 2, wrong: 0, unknown: 0, total: 2 });
  });

  it('counts adjectives with verbs, their forms after the verb forms', () => {
    const s = conjugationStats([ev('a1', 'adj_negative', 'correct'), ev('v1', 'te', 'wrong')], 50);
    expect(s.overall.total).toBe(2);
    expect(s.forms.map((f) => `${f.kind} ${f.form}`)).toEqual(['verb te', 'adjective adj_negative']);
  });
});

describe('weakForms', () => {
  it('ranks forms with enough answers, lowest first', () => {
    const events = [
      ...Array.from({ length: 10 }, (_, i) => ev('v1', 'te', i < 9 ? 'correct' : 'wrong')),
      ...Array.from({ length: 10 }, (_, i) => ev('v1', 'passive', i < 4 ? 'correct' : 'wrong')),
      ...Array.from({ length: 9 }, () => ev('v1', 'nai', 'wrong')),
    ];
    expect(weakForms(conjugationStats(events, 50)).map((f) => f.form)).toEqual(['passive', 'te']);
  });
});

describe('weakWords', () => {
  it('lists verbs and adjectives not solid, latest first', () => {
    const events = [ev('v1', 'te', 'wrong'), ev('a1', 'adj_te', 'wrong'), ev('a1', 'adj_sou', 'correct')];
    const weak = weakWords(events, lists, adjLists);
    expect(weak.map((w) => `${w.word.kind} ${w.word.text}`)).toEqual(['adjective 高[たか]い', 'verb 書[か]く']);
    expect(weak[0]?.missed).toEqual(['adj_te']);
  });

  it('lists verbs not solid, latest first, with the forms missed last', () => {
    const events = [
      ev('v1', 'te', 'correct'),
      ev('v1', 'te', 'correct'),
      ev('v1', 'te', 'correct'), // v1 solid
      ev('v2', 'te', 'wrong'),
      ev('v2', 'nai', 'unknown'),
      ev('v2', 'te', 'correct'), // te fixed, nai still missed
      ev('v3', 'passive', 'wrong'),
      ev('gone', 'te', 'wrong'), // not in any list
    ];
    const weak = weakWords(events, lists, []);
    expect(weak.map((w) => w.word.id)).toEqual(['v3', 'v2']);
    expect(weak[1]?.missed).toEqual(['nai']);
    expect(weak[1]?.recent).toEqual(['wrong', 'unknown', 'correct']);
  });
});
