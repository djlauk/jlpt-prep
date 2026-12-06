import { describe, expect, it } from 'vitest';
import { parseHash, parseLocation, routeHref, ROUTES } from './router.svelte';

describe('parseHash', () => {
  it.each([
    ['', 'home'],
    ['#', 'home'],
    ['#/', 'home'],
    ['#/sprint', 'sprint'],
    ['#/conjugation', 'conjugation'],
    ['#/settings', 'settings'],
    ['#/progress', 'progress'],
    ['#/library', 'library'],
    ['#library', 'library'],
    ['#/library/', 'library'],
    ['#/library?x=1', 'library'],
    ['#/home', 'home'],
    ['#/nope', 'home'],
    ['#/LIBRARY', 'home'],
  ])('%s -> %s', (hash, route) => {
    expect(parseHash(hash)).toBe(route);
  });

  it('round-trips every route', () => {
    for (const r of ROUTES) expect(parseHash(routeHref(r))).toBe(r);
  });
});

describe('parseLocation with parameters', () => {
  it.each([
    ['#/library', { route: 'library', params: [] }],
    ['#/library/sample-n4.yaml', { route: 'library', params: ['sample-n4.yaml'] }],
    ['#/library/Woche%203.yaml/q1', { route: 'library', params: ['Woche 3.yaml', 'q1'] }],
    ['#/library/a%2Fb.yaml', { route: 'library', params: ['a/b.yaml'] }],
    ['#/library//x/', { route: 'library', params: ['x'] }],
    ['#/library/%E0%A4', { route: 'library', params: [] }],
    ['#/library/x?y=1', { route: 'library', params: ['x'] }],
    ['#/nope/x', { route: 'home', params: [] }],
  ])('%s', (hash, loc) => {
    expect(parseLocation(hash)).toEqual(loc);
  });

  it('round-trips encoded parameters', () => {
    const params = ['Woche 3.yaml', 'a/b#c?d', '日本語'];
    expect(parseLocation(routeHref('library', ...params))).toEqual({ route: 'library', params });
  });
});
