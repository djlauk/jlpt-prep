import { DEFAULT_LOCALE, isLocale } from '../i18n/i18n.svelte';
import { DEFAULT_THEME, isThemePreference } from '../theme/theme';
import type { Settings } from './types';

export const SETTINGS_STORAGE_KEY = 'jlpt.settings';

export const DEFAULT_SETTINGS: Readonly<Settings> = {
  language: DEFAULT_LOCALE,
  theme: DEFAULT_THEME,
};

type KeyValueStorage = Pick<Storage, 'getItem' | 'setItem'>;

/**
 * Settings in browser storage. Stand-in until the settings API exists.
 * Invalid or unreadable data falls back to defaults per field; storage
 * errors (private mode, blocked storage) never break the app.
 */
export class LocalSettingsStore {
  readonly #storage: KeyValueStorage | null;

  constructor(storage: KeyValueStorage | null) {
    this.#storage = storage;
  }

  load(): Settings {
    let raw: unknown;
    try {
      const text = this.#storage?.getItem(SETTINGS_STORAGE_KEY);
      raw = text ? JSON.parse(text) : undefined;
    } catch {
      raw = undefined;
    }
    const obj = typeof raw === 'object' && raw !== null ? (raw as Record<string, unknown>) : {};
    return {
      language: isLocale(obj['language']) ? obj['language'] : DEFAULT_SETTINGS.language,
      theme: isThemePreference(obj['theme']) ? obj['theme'] : DEFAULT_SETTINGS.theme,
    };
  }

  save(settings: Settings): void {
    try {
      this.#storage?.setItem(SETTINGS_STORAGE_KEY, JSON.stringify(settings));
    } catch {
      // Not persisted; the in-memory choice still applies for this visit.
    }
  }
}

/** Browser localStorage, or null where access throws. */
export function browserStorage(): KeyValueStorage | null {
  try {
    return globalThis.localStorage ?? null;
  } catch {
    return null;
  }
}
