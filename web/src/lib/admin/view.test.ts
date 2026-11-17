import { describe, expect, it } from 'vitest';
import { parseLocation } from '../router/router.svelte';
import { adminHref, parseAdminView, type AdminView } from './view';

describe('admin views', () => {
  it.each<[string[], AdminView]>([
    [['a.yaml'], { kind: 'set', set: 'a.yaml' }],
    [['a.yaml', 'q1'], { kind: 'edit', set: 'a.yaml', id: 'q1' }],
    [['a.yaml', '+question'], { kind: 'new-question', set: 'a.yaml', groupId: null }],
    [['a.yaml', '+group'], { kind: 'new-group', set: 'a.yaml' }],
    [['a.yaml', 'g1', '+question'], { kind: 'new-question', set: 'a.yaml', groupId: 'g1' }],
    [[], { kind: 'invalid' }],
    [['a.yaml', '+nope'], { kind: 'invalid' }],
    [['a.yaml', 'g1', 'x'], { kind: 'invalid' }],
    [['a.yaml', '+group', '+question'], { kind: 'invalid' }],
    [['a.yaml', 'g1', '+question', 'x'], { kind: 'invalid' }],
  ])('%j', (params, view) => {
    expect(parseAdminView(params)).toEqual(view);
  });

  it('round-trips through the hash', () => {
    const views: Exclude<AdminView, { kind: 'invalid' }>[] = [
      { kind: 'set', set: 'Woche 3.yaml' },
      { kind: 'edit', set: 'a.yaml', id: 'q1' },
      { kind: 'new-question', set: 'a.yaml', groupId: null },
      { kind: 'new-question', set: 'a.yaml', groupId: 'g1' },
      { kind: 'new-group', set: 'a.yaml' },
    ];
    for (const v of views) expect(parseAdminView(parseLocation(adminHref(v)).params)).toEqual(v);
  });
});
