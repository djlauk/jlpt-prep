import { describe, expect, it } from 'vitest';
import { pickLanguage } from './language';
import { newSessionId, seededRng, shuffle } from './random';

describe('pickLanguage', () => {
  const map = { de: 'Deutsch', ja: '日本語' };

  it('prefers the UI language, then the set default, then the first entry', () => {
    expect(pickLanguage(map, 'ja', 'de')).toEqual({ lang: 'ja', text: '日本語' });
    expect(pickLanguage(map, 'en', 'de')).toEqual({ lang: 'de', text: 'Deutsch' });
    expect(pickLanguage(map, 'en', 'fr')).toEqual({ lang: 'de', text: 'Deutsch' });
  });

  it('returns null without text', () => {
    expect(pickLanguage(undefined, 'en', 'en')).toBeNull();
    expect(pickLanguage({}, 'en', 'en')).toBeNull();
  });
});

describe('random helpers', () => {
  it('shuffles into a new permutation, deterministically per seed', () => {
    const items = [1, 2, 3, 4, 5, 6];
    const a = shuffle(items, seededRng(42));
    expect([...a].sort()).toEqual(items);
    expect(shuffle(items, seededRng(42))).toEqual(a);
    expect(items).toEqual([1, 2, 3, 4, 5, 6]);
  });

  it('creates session IDs the server accepts', () => {
    const ids = new Set(Array.from({ length: 50 }, newSessionId));
    expect(ids.size).toBe(50);
    for (const id of ids) expect(id).toMatch(/^[0-9A-Za-z]{22}$/);
  });
});
