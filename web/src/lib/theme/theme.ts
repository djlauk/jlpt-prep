/** Theme preference. "system" follows prefers-color-scheme. */
export type ThemePreference = 'system' | 'light' | 'dark';

export const THEME_PREFERENCES: readonly ThemePreference[] = ['system', 'light', 'dark'];

export const DEFAULT_THEME: ThemePreference = 'system';

export function isThemePreference(v: unknown): v is ThemePreference {
  return typeof v === 'string' && (THEME_PREFERENCES as readonly string[]).includes(v);
}

type ThemeTarget = Pick<Element, 'setAttribute' | 'removeAttribute'>;

/**
 * Applies the preference to the root element via data-theme. "system"
 * removes the attribute so the prefers-color-scheme media query decides.
 */
export function applyTheme(pref: ThemePreference, root: ThemeTarget = document.documentElement): void {
  if (pref === 'system') {
    root.removeAttribute('data-theme');
  } else {
    root.setAttribute('data-theme', pref);
  }
}
