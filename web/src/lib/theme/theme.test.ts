import { describe, expect, it } from 'vitest';
import tokens from '../../styles/tokens.css?raw';
import { applyTheme, isThemePreference } from './theme';

function fakeRoot() {
  const attrs = new Map<string, string>();
  return {
    attrs,
    setAttribute: (k: string, v: string) => void attrs.set(k, v),
    removeAttribute: (k: string) => void attrs.delete(k),
  };
}

describe('applyTheme', () => {
  it('sets data-theme for manual choices', () => {
    const root = fakeRoot();
    applyTheme('dark', root);
    expect(root.attrs.get('data-theme')).toBe('dark');
    applyTheme('light', root);
    expect(root.attrs.get('data-theme')).toBe('light');
  });

  it('removes data-theme for system', () => {
    const root = fakeRoot();
    applyTheme('dark', root);
    applyTheme('system', root);
    expect(root.attrs.has('data-theme')).toBe(false);
  });
});

describe('isThemePreference', () => {
  it('accepts known values only', () => {
    expect(isThemePreference('system')).toBe(true);
    expect(isThemePreference('dark')).toBe(true);
    expect(isThemePreference('blue')).toBe(false);
    expect(isThemePreference(undefined)).toBe(false);
  });
});

describe('tokens.css', () => {
  // Plain CSS cannot share a block between a selector and a media query,
  // so the dark palette exists twice. This keeps the copies identical.
  it('has identical dark palettes for manual and system dark mode', () => {
    const manual = /:root\[data-theme='dark'\]\s*\{([^}]*)\}/.exec(tokens)?.[1];
    const system = /:root:not\(\[data-theme\]\)\s*\{([^}]*)\}/.exec(tokens)?.[1];
    const norm = (s: string | undefined) => s?.replace(/\s+/g, ' ').trim();
    expect(manual).toBeDefined();
    expect(norm(system)).toBe(norm(manual));
  });
});
