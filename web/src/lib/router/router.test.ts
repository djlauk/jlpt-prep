import { describe, expect, it } from 'vitest';
import { parseHash, routeHref, ROUTES } from './router.svelte';

describe('parseHash', () => {
  it.each([
    ['', 'home'],
    ['#', 'home'],
    ['#/', 'home'],
    ['#/sprint', 'sprint'],
    ['#/settings', 'settings'],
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
