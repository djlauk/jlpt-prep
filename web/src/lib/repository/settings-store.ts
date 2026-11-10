import { DEFAULT_LOCALE, isLocale } from '../i18n/i18n.svelte';
import { DEFAULT_THEME, isThemePreference } from '../theme/theme';
import type { Settings } from './types';

export const SETTINGS_STORAGE_KEY = 'jlpt.settings';

export const SPRINT_COUNT_MIN = 1;
export const SPRINT_COUNT_MAX = 50;

export const DEFAULT_SETTINGS: Readonly<Settings> = {
  language: DEFAULT_LOCALE,
  theme: DEFAULT_THEME,
  furigana: true,
  sprintCount: 10,
};

export function isSprintCount(v: unknown): v is number {
  return Number.isInteger(v) && (v as number) >= SPRINT_COUNT_MIN && (v as number) <= SPRINT_COUNT_MAX;
}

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
      furigana: typeof obj['furigana'] === 'boolean' ? obj['furigana'] : DEFAULT_SETTINGS.furigana,
      sprintCount: isSprintCount(obj['sprintCount']) ? obj['sprintCount'] : DEFAULT_SETTINGS.sprintCount,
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
