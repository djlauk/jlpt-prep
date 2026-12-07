import { describe, expect, it } from 'vitest';
import { isOn, kindProblem, levelsSummary, startReason, type KindState } from './setup';

const ready: KindState = { enabled: true, hasLists: true, levels: ['N5'], forms: ['te'] };
const off: KindState = { ...ready, enabled: false };
const noLists: KindState = { ...ready, hasLists: false };

describe('conjugation setup rules', () => {
  it('drills a kind only when it is on and has lists', () => {
    expect(isOn(ready)).toBe(true);
    expect(isOn(off)).toBe(false);
    expect(isOn(noLists)).toBe(false);
  });

  it('reports a problem only for an active kind', () => {
    expect(kindProblem({ ...ready, levels: [] })).toBe('noLevel');
    expect(kindProblem({ ...ready, forms: [] })).toBe('noForm');
    expect(kindProblem({ ...ready, levels: [], forms: [] })).toBe('noLevel');
    expect(kindProblem({ ...off, levels: [], forms: [] })).toBeNull();
    expect(kindProblem({ ...noLists, forms: [] })).toBeNull();
    expect(kindProblem(ready)).toBeNull();
  });

  it('gives the first reason Start is disabled', () => {
    expect(startReason({ verbs: ready, adjectives: off }, true, 10)).toBeNull();
    expect(startReason({ verbs: noLists, adjectives: { ...noLists, enabled: false } }, true, 0)).toBe('noLists');
    expect(startReason({ verbs: off, adjectives: off }, true, 0)).toBe('reason.noneEnabled');
    // A stored switch without lists does not count as on.
    expect(startReason({ verbs: noLists, adjectives: off }, true, 0)).toBe('reason.noneEnabled');
    expect(startReason({ verbs: { ...ready, levels: [] }, adjectives: off }, true, 0)).toBe('reason.verbs.noLevel');
    expect(startReason({ verbs: ready, adjectives: { ...ready, forms: [] } }, true, 5)).toBe('reason.adjectives.noForm');
    expect(startReason({ verbs: ready, adjectives: off }, false, 10)).toBe('reason.count');
    expect(startReason({ verbs: ready, adjectives: off }, true, 0)).toBe('reason.empty');
  });

  it('summarizes levels in JLPT order', () => {
    expect(levelsSummary(['N4', 'N5'])).toBe('N5, N4');
    expect(levelsSummary([])).toBe('–');
  });
});
